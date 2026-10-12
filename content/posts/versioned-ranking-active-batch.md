---
title: "랭킹을 다시 계산하는 동안 이전 결과를 계속 보여 주기"
date: "2026-10-12"
description: "최고 기록과 동률 정렬을 고정하고 불변 배치 생성 후 활성 포인터를 바꿔 조회 일관성을 유지한다."
tags: ["postgresql", "ranking", "batch", "consistency"]
category: "backend"
published: true
---

랭킹 테이블의 삭제와 재적재를 여러 트랜잭션으로 커밋하면 재계산 중의 조회가 빈 결과나 일부 행을 볼 수 있다. 하나의 트랜잭션에서 DELETE와 INSERT를 수행하는 경우에는 MVCC로 커밋 전 변경이 다른 조회에 노출되지 않지만, 긴 트랜잭션의 비용이 생긴다. 계산이 오래 걸릴수록 이 구간도 길어진다.

새 배치에 계산 결과를 저장하고, 적재가 끝나면 활성 배치 ID를 바꾼다. 조회는 활성 배치의 행을 읽는다.

## 최고 기록과 동률 규칙부터 정한다

예제에서는 사용자별 최고 점수 하나를 고르고, 같은 점수면 먼저 달성한 사용자를 앞에 둔다. 시각도 같으면 사용자 ID로 순서를 고정한다. 점수는 클수록 좋고 null은 허용하지 않는다.

```sql
WITH records(user_id, score, achieved_at) AS (
    VALUES ('A', 90, 1), ('A', 100, 3),
           ('B', 100, 2), ('C', 80, 1)
), best AS (
    SELECT *, row_number() OVER (
        PARTITION BY user_id
        ORDER BY score DESC, achieved_at, user_id
    ) AS n
    FROM records
)
SELECT user_id, score,
       row_number() OVER (
           ORDER BY score DESC, achieved_at, user_id
       ) AS position
FROM best
WHERE n = 1
ORDER BY position;
```

`achieved_at`은 순서를 보여 주기 위한 합성 정수다. 실제 스키마에서는 시각과 필요하다면 기록 ID까지 넣어 선택을 결정적으로 만든다. `row_number`, `rank`, `dense_rank`는 동률 처리 의미가 다르다. [PostgreSQL window 함수](https://www.postgresql.org/docs/18/functions-window.html)

위 예제는 모든 사용자에게 고유한 표시 위치를 부여한다. 같은 점수에 같은 등수를 주려면 점수 기준 `rank`와 페이지용 정렬 키를 구분한다. ID까지 rank의 정렬 키에 넣으면 동률이 사라진다.

## 결과를 배치 단위로 저장한다

```text
ranking_batch
  id, category, rule_version, source_boundary, status

ranking_entry
  batch_id, user_id, score, position

ranking_active
  category, batch_id, generation
```

`source_boundary`는 어느 입력까지 계산했는지 나타낸다. 변경이 가능한 원본에서 최대 ID만 기록했다고 스냅샷이 고정되는 것은 아니다. 스냅샷이나 append-only 기록, 별도 추출본 등 재현 가능한 경계를 선택한다.

`rule_version`은 점수 계산이나 유효 기록 판단이 달라졌을 때 구분한다. 입력이 같아도 규칙이 바뀌면 결과가 달라질 수 있다.

## 준비가 끝난 배치만 활성화한다

새 배치는 `BUILDING`으로 시작한다. 결과 적재와 중복 사용자·행 수·정렬 검증이 끝나면 `READY`로 바꾼다. 조회는 활성 포인터가 가리키는 배치만 읽는다.

활성화는 짧은 트랜잭션에서 수행한다. 현재 generation 또는 이전 batch ID를 조건으로 비교해 오래된 계산 작업이 나중에 최신 배치를 덮어쓰지 않도록 한다. 조건이 맞지 않으면 source boundary를 비교해 재계산 또는 폐기 여부를 결정한다.

```text
기존 활성 배치 41 조회 유지
  → 새 배치 42 적재
  → 42 검증 완료
  → 활성 포인터 41 → 42
  → 보존 기간 이후 41 정리
```

계산 자체를 긴 트랜잭션으로 묶지 않아도 되지만, 준비되지 않은 배치는 활성화할 수 없다는 제약을 모든 쓰기 경로에서 유지해야 한다.

## 한 요청과 여러 페이지의 일관성

조회 요청 안에서 활성 batch ID를 한 번만 결정하고 그 ID로 count와 목록을 읽는다. 다음 페이지 커서에도 batch ID를 포함하면 중간에 활성 배치가 바뀌어도 같은 결과 집합을 이어서 볼 수 있다.

구배치는 커서가 유효한 동안 남겨야 한다. 이미 정리된 배치의 커서는 최신 배치에 조용히 적용하지 않고 만료 응답을 반환한다. 캐시 키에도 batch ID와 규칙 버전을 포함해 이전 계산 결과가 새 배치에 섞이지 않게 한다.

사용자 프로필을 별도 조회하면 순위는 배치 시점, 프로필은 현재 시점일 수 있다. 이것이 허용되는지 응답 계약에서 구분한다.

## 실행 결과와 남은 검증

위 SQL은 2026-10-12에 로컬 Docker의 PostgreSQL 18.4, Linux aarch64에서 실행했다. 합성 기록 네 건의 결과는 다음과 같았다.

| 사용자 | 최고 점수 | 표시 위치 |
|---|---|---|
| B | 100 | 1 |
| A | 100 | 2 |
| C | 80 | 3 |

A의 낮은 기록이 제외되고 같은 점수에서는 먼저 달성한 B가 앞선다. 이는 최고 기록 선택과 동률 정렬만 확인한 결과다.

활성 배치 교체는 검증하지 않았다. 남은 테스트 항목은 적재 도중 종료, 두 배치의 역순 완료, 페이지 사이 활성화, 구배치 정리와 조회의 경합이다. 각 조건에서 한 요청이 같은 배치의 행만 읽는지 확인한다.
