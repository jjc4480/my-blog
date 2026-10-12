# 기술 블로그 초안 22편

2026-10-12 작성. 선정한 6편은 `content/posts/`에 `published: true`로 설정했고, 나머지 16편은 `content/drafts/`에 미발행 상태로 보관한다. 초안 작성 단계에는 기존 게시물과 앱 코드를 수정하지 않았다. 게시 준비 중 운영본 보존을 위해 기존 콘텐츠를 복원했다. 이 목록은 편집용이며 게시물 본문에 포함되지 않는다.

## 작성 방향

- 기존처럼 문제를 바로 제시하고 코드·상태 전이·실패 조건을 중심으로 설명한다.
- 사용자가 제공한 주제만으로 실제 장애 이력이나 선택한 구현을 단정하지 않았다. 본문의 설계와 데이터는 공개용 예제다.
- 경험을 추가할 때는 아래 항목에서 실제 사실을 받아 한두 문단으로 보완한다. 구현 선택이 예제와 다르면 예제를 실제 선택에 맞춰 고친다.
- 회사 코드·업무 규칙·화면·로그·운영 설정을 가져오지 않았다. 도메인과 식별자는 합성 값이다.
- 실행하지 않은 검증은 기대 결과 또는 검증 계획으로 표시했다. 성능 수치는 만들지 않았다.

## 초안 목록

### 백엔드 설계·구현

| 초안 | 실제 경험을 보완할 지점 |
|---|---|
| [결제 승인과 DB 저장 사이에서 실패하면 어떻게 복구할까](../../content/drafts/payment-outbox-idempotency-recovery.md) | 실제로 발생했던 실패 구간과, 승인 여부를 확인했던 방법 |
| [MySQL에서 PostgreSQL로 옮길 때 SQL보다 먼저 확인할 것](../../content/drafts/mysql-postgresql-behavior-migration.md) | 호환되지 않았던 쿼리 또는 화면 동작 한 가지와 전환 방식 |
| [Redis Pub/Sub 공유 구독의 수명은 누가 소유해야 할까](../../content/drafts/redis-shared-subscription-lifecycle.md) | 끊김이나 해제 경합의 발생 순서와 선택한 구독 소유자 |
| [Teams와 Slack 봇에서 채널 처리와 도구 실행 분리하기](../../content/drafts/llm-bot-channel-adapter-tool-execution.md) | 채널 추가 또는 Python→Go 전환에서 실제로 유지한 계약 |
| [구매와 재고 API의 일괄 처리를 멱등하게 만들기](../../content/drafts/purchase-inventory-idempotent-batch.md) | 공개 가능한 중복 요청 증상과 전체 롤백을 선택한 이유 |
| [주문 동기화 워커의 재시도와 누락 대사 분리하기](../../content/drafts/order-sync-worker-reconciliation.md) | enqueue 실패를 어떻게 처리했고 누락을 무엇으로 찾았는지 |

### AI 개발 도구·검증

| 초안 | 실제 경험을 보완할 지점 |
|---|---|
| [Codex와 Claude의 공통 설정을 원본 하나에서 생성하기](../../content/drafts/shared-agent-config-export.md) | 중복 관리하던 설정과 도구별로 달랐던 입력 형식 |
| [AI 코드 리뷰에서 역할과 검증 근거를 나누는 방법](../../content/posts/ai-review-scope-evidence.md) | 코드 리뷰와 흐름 리뷰에서 각각 발견한 결함의 익명 사례 |
| [편집 훅으로 생성 코드 수정과 규칙 위반을 잡기](../../content/drafts/generated-code-edit-hooks.md) | 생성 파일 오수정 사례와 훅의 오탐을 줄인 방법 |
| [스킬 마켓플레이스의 설치 계약과 Go CLI 구조](../../content/drafts/skill-marketplace-go-cli-tui.md) | 설치·갱신에서 실제로 처리한 실패와 CLI/TUI 분리 이유 |
| [MSA 변경에서 에이전트의 작업 순서를 계약 중심으로 잡기](../../content/drafts/msa-agent-contract-verification.md) | 계약 변경 때문에 순서를 조정했던 작업 사례 |

### 개별 구현·최적화

| 초안 | 실제 경험을 보완할 지점 |
|---|---|
| [배치 조회와 엑셀 스트리밍에서 메모리가 남는 지점](../../content/drafts/batch-query-excel-stream-memory.md) | 기존 병목 위치와 공개 합성 데이터의 메모리 측정 |
| [gRPC 컴파일 서비스를 붙일 때 결과를 어느 버전에 저장할까](../../content/drafts/grpc-compile-service-job-state.md) | 컴파일 결과 역전 또는 timeout을 어떻게 다뤘는지 |
| [SQS와 Lambda에서 실패한 메시지만 다시 처리하기](../../content/posts/sqs-lambda-partial-batch-failure.md) | 사용 큐의 종류와 중복 발송을 관찰한 조건 |
| [스키마에서 Redis 연동 코드를 생성할 때 나눌 계층](../../content/drafts/redis-schema-go-code-generation.md) | 실제 DSL 범위와 AST 발견에서 제한한 선언 형태 |
| [PostgreSQL bulk upsert의 중복 키와 청크 경계](../../content/posts/postgres-bulk-upsert-dedup-chunks.md) | 중복이 유입된 경로와 실제로 선택한 winner 정책 |
| [gRPC status와 GraphQL 오류 코드를 연결하는 방법](../../content/posts/grpc-errdetails-graphql-error-mapping.md) | 기존 문자열 분기를 어떤 안정적인 코드로 바꿨는지 |
| [랭킹을 다시 계산하는 동안 이전 결과를 계속 보여 주기](../../content/posts/versioned-ranking-active-batch.md) | 동률 규칙과 재계산 중 조회를 유지한 방식 |
| [GraphQL 입력 확장에서 누락과 null을 구분하기](../../content/posts/graphql-input-options-compatibility.md) | 실제 공통·항목별 옵션의 누락과 null 정책 |
| [S3 저장소를 바꾸면서 기존 파일 주소 유지하기](../../content/drafts/s3-storage-migration-read-fallback.md) | 유지해야 했던 링크 형태와 fallback 제거 기준 |
| [Lambda 이미지와 영상 처리에서 작업 경계를 나누기](../../content/drafts/lambda-media-processing-pipeline.md) | EXIF·메모리·FFmpeg 중 실제 실패 조건과 공개 재현 결과 |
| [규칙 기반 전처리와 ONNX 추론 API의 경계 정하기](../../content/drafts/rules-onnx-inference-api.md) | 규칙과 모델의 역할을 나눈 이유와 공개 가능한 평가 범위 |

## 실행한 예제 검증

- PostgreSQL bulk upsert: PostgreSQL 18.4, Linux aarch64, Docker `postgres:18.4-alpine`에서 네 가지 assertion 통과. 동일 문장의 중복 키 오류, 별도 문장의 구버전 덮어쓰기, revision 조건 방어, PL/pgSQL 하위 트랜잭션 롤백을 확인했다. [재현 SQL](../../examples/postgres-bulk-upsert/verify.sql)
- 랭킹: 같은 환경에서 본문의 합성 기록 네 건을 실행해 `B/100/1`, `A/100/2`, `C/80/3` 결과를 확인했다. 활성 배치 전환은 미구현·미검증이다.
- 그 밖의 글은 설계 및 검증 시나리오 초안이다. 외부 서비스 연동이나 성능·품질 평가를 실행한 것으로 해석하지 않는다.

## 기존 글과 구분한 범위

- 리더보드 캐시 글과 신규 랭킹 글: 신규 글은 집계 규칙·불변 배치·활성 포인터·페이지 일관성에 집중한다.
- 이벤트 기반 아키텍처 글과 결제·워커 글: 신규 글은 외부 승인 불명확 상태와 큐 등록 누락의 복구 경계를 구분한다.
- DataLoader 글과 엑셀 글: 신규 글은 조회부터 파일 업로드까지의 메모리 수명과 결과 동등성을 다룬다.
- 기존 AI 도구 글과 신규 5편: 개념 소개보다 설정 생성·리뷰 증거·훅 검사·설치 트랜잭션·계약 검증에 집중한다.

## 저장소 검증

- `bun run build` 통과. Markdown을 포함한 프로덕션 빌드 완료.
- `bun run check` 통과. Svelte 오류 0개, 경고 0개.
- 기존 frontmatter 파서로 초기 22편의 필수 메타데이터 확인. 게시 준비에서 6편만 `published: true`로 전환했다.
- 코드 블록 경계, 검증 섹션, 이 목록의 22개 링크 포함 여부 확인.
- 브라우저에서의 시각적 검수와 실제 게시·배포는 수행하지 않았다.

## 1차 게시 대상

- [ai-review-scope-evidence](../../content/posts/ai-review-scope-evidence.md)
- [graphql-input-options-compatibility](../../content/posts/graphql-input-options-compatibility.md)
- [grpc-errdetails-graphql-error-mapping](../../content/posts/grpc-errdetails-graphql-error-mapping.md)
- [postgres-bulk-upsert-dedup-chunks](../../content/posts/postgres-bulk-upsert-dedup-chunks.md)
- [sqs-lambda-partial-batch-failure](../../content/posts/sqs-lambda-partial-batch-failure.md)
- [versioned-ranking-active-batch](../../content/posts/versioned-ranking-active-batch.md)

운영 사이트와 저장소의 기존 콘텐츠 차이를 확인하고 운영 글 38편의 본문과 메타데이터를 보존했다.

## 1차 게시 준비 검증

- 선택한 6편은 빌드된 사이트맵에 포함되며 `content/drafts/`의 초안은 제외됨을 확인했다.
- `bun run check`, `bun run build`, `bunx vitest run` 통과. 기존 테스트 17개 통과.
- upsert 재현 SQL을 `static/examples/postgres-bulk-upsert.sql`로 제공하도록 연결했다.
- 게시 준비 당시 운영 글 38편 중 17편이 로컬 공개 목록에 없었다. 누락된 14개 파일과 기존 글의 공개 상태·메타데이터를 운영 배포본에서 복원했다.
- GitHub main을 fetch했지만 현재 HEAD와 같은 `2d73f6a`였다. 운영 앱 번들에서도 로컬과 다른 로딩 구조를 확인했다.
- 복원 후 기존 38편의 본문·코드 블록·링크·이미지가 운영본과 일치하는지 새 빌드에서 비교해 통과했다. 새 공개 목록은 기존 38편 + 신규 6편이다.
