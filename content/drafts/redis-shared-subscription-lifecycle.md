---
title: "Redis Pub/Sub 공유 구독의 수명은 누가 소유해야 할까"
date: "2026-10-12"
description: "요청 context와 공유 구독을 분리하고 해제 경합, 재연결, 버퍼 포화와 스냅샷 동기화를 설계한다."
tags: ["redis", "go", "concurrency", "pubsub"]
category: "backend"
published: false
---

같은 Redis 채널을 여러 클라이언트가 보고 있다면 서버 프로세스 안에서 구독 하나를 공유할 수 있다. Redis 연결과 수신 루프를 줄일 수 있지만, 이제 연결의 수명이 개별 HTTP 요청보다 길어진다.

첫 요청의 context로 공유 구독을 만들면 첫 사용자가 떠날 때 다른 사용자도 메시지를 받지 못할 수 있다. 공유 자원을 누가 만들었는지와 누가 소유하는지는 다르다.

## manager와 listener의 수명 분리

```text
서비스 context
  └─ SubscriptionManager
       └─ channel entry (generation 7)
            ├─ Redis 수신 루프
            ├─ listener A ← 요청 A context
            └─ listener B ← 요청 B context
```

공유 entry의 context는 서비스 context에서 파생한다. 요청 context는 해당 listener를 제거하는 데만 사용한다. 서비스 종료는 모든 entry를 정리하고, 마지막 listener 해제는 해당 entry를 정리한다. context 취소 전파의 기본 동작은 [Go context 설명](https://go.dev/blog/context)을 따른다.

entry에는 채널명, generation, listener 집합, 시작 완료 신호, 종료 상태를 둔다. 구독을 map에 넣었다고 Redis의 subscribe 확인까지 끝난 것은 아니므로, 준비 완료와 등록 완료도 구분한다.

## 마지막 해제와 새 구독이 겹칠 때

문제가 되는 순서는 다음과 같다.

1. A가 마지막 listener를 해제한다.
2. 기존 entry의 종료 처리가 시작된다.
3. B가 같은 채널에 들어와 새 entry를 만든다.
4. 기존 종료 콜백이 채널명만 보고 map에서 entry를 지운다.

마지막 단계가 새 entry까지 지워 버릴 수 있다. map에서 제거할 때 채널명뿐 아니라 entry의 동일성 또는 generation을 비교한다.

```go
// 개념 코드: mu 아래에서 map 소유권만 분리한다.
m.mu.Lock()
if m.entries[channel] == oldEntry {
    delete(m.entries, channel)
}
m.mu.Unlock()

// 취소와 네트워크 종료는 전역 잠금 밖에서 수행한다.
oldEntry.cancel()
```

종료 함수는 여러 번 호출돼도 안전해야 한다. 또한 오래된 entry의 `UNSUBSCRIBE`가 새 entry의 구독을 해제하지 않도록 Redis 구독 객체를 분리하거나, 연결 단위 명령을 직렬화해야 한다. map 비교만으로 네트워크 명령의 경합까지 막히지는 않는다.

## send와 close의 소유자 하나 정하기

listener 채널을 누가 닫는지도 정해야 한다. unsubscribe가 채널을 닫는 동안 fan-out 루프가 전송하면 panic이 날 수 있다. 채널 포인터를 복사한 후 mutex를 풀었다고 안전해지는 것은 아니다.

한 가지 구현은 entry의 이벤트 루프가 listener 추가·삭제·전송·close를 모두 처리하게 하는 것이다. 요청 취소는 삭제 명령을 보내고, 실제 close는 루프가 수행한다. 명령 전송 자체도 manager 종료 신호와 함께 select해 종료 중인 루프를 무한히 기다리지 않도록 한다.

느린 listener 하나가 전체 전송을 막지 않게 버퍼를 둔다. 버퍼가 차면 이벤트를 조용히 버리는 대신, 해당 listener를 재동기화 상태로 바꾸거나 종료 후 스냅샷 재조회를 요구한다. 단순 현재값 표시라면 최신값으로 병합하는 정책도 가능하지만, 모든 이벤트가 의미 있는 업무에는 맞지 않는다.

## 재연결은 유실 복구가 아니다

Redis Pub/Sub은 연결이 끊긴 동안의 메시지를 보관해 다시 전달하는 방식이 아니다. [Redis의 전달 의미](https://redis.io/docs/latest/develop/pubsub/#delivery-semantics)는 at-most-once다. 재구독에 성공해도 끊긴 구간은 비어 있을 수 있다.

그래서 화면 상태 알림에는 이벤트를 변경 통지로 사용하고 DB 스냅샷을 진실의 원본으로 두는 편이 다루기 쉽다. 개별 이벤트를 빠짐없이 처리해야 한다면 내구성 있는 로그와 소비 위치가 필요하다.

## 초기 스냅샷과 이벤트 사이의 틈

스냅샷을 먼저 읽고 구독하면 그 사이 변경을 놓친다. 구독을 먼저 시작하면 스냅샷에 이미 포함된 이벤트를 다시 적용할 수 있다.

예제 정책은 구독 확인 후 이벤트를 임시 버퍼에 모으고, version을 포함한 스냅샷을 읽는 것이다. 스냅샷 이하 version은 버리고 이후 이벤트만 적용한다. 버전은 같은 데이터 범위에서 비교 가능해야 하고, 스냅샷의 내용과 version도 일관되게 읽혀야 한다.

단, version을 붙이는 것만으로 DB 커밋과 이벤트 발행 사이 유실은 없어지지 않는다. 화면의 주기적 재조회나 재접속 시 전체 동기화를 함께 둔다. 버퍼가 넘쳤을 때도 같은 복구 경로를 사용한다.

## 동시성 검증 시나리오

아래는 실제 실행 결과가 아닌 검증 기준이다. 시간 지연에 기대기보다 barrier를 두어 경합 순서를 고정한다.

| 재현 조건 | 확인할 결과 |
|---|---|
| A와 B 구독 후 A 취소 | B는 계속 수신 |
| 마지막 해제 직후 같은 채널 재구독 | 이전 종료가 새 entry를 제거하지 않음 |
| 전송 중 listener 해제 | send on closed channel 없음 |
| Redis 연결 중단 후 복구 | 재조회 전 상태를 최신으로 표시하지 않음 |
| listener 버퍼 포화 | 정해진 재동기화 정책 실행 |

race detector는 공유 메모리 접근을 찾는 데 쓰고, 메시지 누락과 수명 오류는 별도 assertion으로 확인한다. race 테스트 통과만으로 이 동작 전체가 보장되지는 않는다.
