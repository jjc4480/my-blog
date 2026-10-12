---
title: "gRPC 컴파일 서비스를 붙일 때 결과를 어느 버전에 저장할까"
date: "2026-10-12"
description: "프로젝트 저장, 컴파일 작업 식별, 결과와 오류 반영, 공개 상태 전환을 버전 단위로 연결한다."
tags: ["grpc", "compiler", "versioning", "backend"]
category: "backend"
published: false
---

프로젝트를 저장한 뒤 외부 컴파일 서비스를 호출하면 결과가 돌아오는 동안 프로젝트가 다시 바뀔 수 있다. 먼저 요청한 컴파일이 늦게 끝나 최신 결과를 덮어쓰는 경우도 생긴다.

요청의 대상이 프로젝트 ID 하나뿐이면 어느 소스를 컴파일했는지 구분하기 어렵다. 프로젝트의 불변 revision과 컴파일 작업 ID를 함께 사용한다.

## 저장과 작업 등록

```text
프로젝트 revision 저장
  + compile_job 생성
  + 작업 발행 의도 저장
        ↓
워커가 revision의 소스를 읽음
        ↓
gRPC 컴파일 호출
        ↓
job에 결과 저장
        ↓
조건을 만족하면 프로젝트의 공개 revision 변경
```

프로젝트 저장 후 메모리 큐에만 작업을 넣으면 프로세스 종료 때 작업이 사라질 수 있다. 저장된 `QUEUED` 작업을 다시 찾거나 Outbox를 통해 발행할 수 있게 한다. 컴파일 입력도 호출 시점의 최신 파일이 아니라 해당 revision에 고정한다.

## gRPC 계약에 넣을 식별자

```protobuf
syntax = "proto3";
package sample.compiler;

message CompileRequest {
  string job_id = 1;
  string project_id = 2;
  string revision_id = 3;
  string source_digest = 4;
}

message CompileResult {
  string job_id = 1;
  string revision_id = 2;
  bool succeeded = 3;
  string artifact_key = 4;
  repeated string diagnostics = 5;
}
```

이 스키마는 작업 식별과 상태 관리에 필요한 필드만 포함한다. 소스 전달 방식, 크기 제한, 컴파일 옵션, 도구 체인 버전도 계약에 포함해야 재현할 수 있다. 같은 revision이라도 옵션이나 컴파일러가 달라지면 결과가 달라질 수 있다.

업무상 컴파일 실패와 RPC 실패는 구분한다. 문법 오류는 정상적인 작업 결과일 수 있고, 연결 오류는 결과를 아직 모른다는 뜻일 수 있다. gRPC의 상태와 상세 오류 구조는 [오류 처리 문서](https://grpc.io/docs/guides/error/)를 기준으로 매핑한다.

## timeout 이후 작업 조회

클라이언트 deadline이 지났을 때 서버가 이미 결과를 저장했을 수 있다. 작업 ID를 유지하고 상태 조회 또는 동일 ID 재호출의 멱등성을 제공해야 한다. 새 작업 ID로 무조건 다시 호출하면 같은 컴파일이 반복될 수 있다.

취소도 요청과 완료를 구분한다. 작업 상태를 `CANCEL_REQUESTED`로 기록하고, 결과가 이미 확정됐다면 정책에 따라 결과를 보존한다. 늦게 도착한 완료 응답이 취소 상태를 덮어써도 되는지 명시한다.

## 결과 반영 조건

컴파일 결과는 항상 해당 job에 저장한다. 프로젝트의 최신 공개 결과로 채택할지는 별도로 판단한다.

```sql
UPDATE sample_project
SET published_revision_id = $1, artifact_key = $2
WHERE id = $3 AND desired_revision_id = $1 AND desired_job_id = $4;
```

같은 revision의 옵션·컴파일러가 달라질 수 있으므로 채택하려는 job ID도 비교한다. 이 SQL은 최소한의 비교 조건이다. 실제 반영 트랜잭션에서는 job이 성공했는지, 결과 revision이 일치하는지, 업로드한 artifact를 읽을 수 있는지도 확인한다. 영향받은 행이 없으면 오래된 작업의 결과로 보관하고 현재 공개 포인터를 바꾸지 않는다.

새 revision 컴파일이 실패했을 때 기존 성공 결과를 계속 공개할지, 비공개로 바꿀지도 제품 계약이다. `latest_revision`과 `published_revision`을 같은 필드로 표현하면 이 정책을 다루기 어렵다.

## 산출물과 오류 저장

큰 바이너리는 객체 저장소에 두고 DB에는 key와 digest를 저장한다. artifact 업로드가 끝나기 전에 공개 포인터를 전환하지 않는다. DB 반영에 실패한 고아 artifact는 별도 정리 작업으로 회수할 수 있다.

진단 메시지는 개수와 길이를 제한하고 원본 소스, 내부 경로, 환경변수를 그대로 공개하지 않는다. 사용자 오류와 내부 장애의 메시지를 분리하면 클라이언트 분기도 안정적이다.

## 검증 시나리오

컴파일러 연동 테스트는 실행하지 않았다. 테스트 서버에서 두 작업의 완료 순서를 제어해 다음 조건을 확인한다.

- revision A 요청 후 B를 요청하고 B→A 순서로 완료해도 공개 결과는 B다.
- 같은 job을 두 번 수신해도 결과 식별자가 바뀌지 않는다.
- artifact 저장 실패 시 job과 프로젝트가 성공으로 표시되지 않는다.
- deadline 이후 완료된 작업을 조회해 결과를 회수할 수 있다.
- 컴파일 오류가 RPC 연결 오류와 다른 코드로 전달된다.

그다음 실제 컴파일러에서 동일 입력·옵션·버전으로 결과를 비교한다. 전송 구조의 검증과 컴파일 결과의 재현성은 나눠서 기록한다.
