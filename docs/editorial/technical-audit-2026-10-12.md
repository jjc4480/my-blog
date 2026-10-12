# 기술 글 전체 검토 — 2026-10-12

검토 기준 revision: `b397b46`. 공개 글 44편과 비공개 글·초안 21편, 총 65편을 읽었다. 47편에서 오류·과도한 단정·빠진 전제·근거 없는 수치 등을 수정했다. 나머지 18편에서는 이번 범위의 명확한 오류를 찾지 못했다. 공개 여부는 변경하지 않았다.

## 주요 수정

- 결제·이벤트: READY의 로컬 취소 조건, 취소 후 늦은 승인, Outbox 발행과 DB 저장의 경계, 잘못된 메시지 삭제 시 누락 가능성을 구분했다.
- 실행 코드: DataLoader의 타입 불일치와 진행 중 조회 공유, Ent soft delete의 실행 경로, Redis 그룹 시작 ID, TypeScript 설정 조합, JavaScript 예제 출력을 수정했다.
- 인증: 세션 재발급, SameSite·HttpOnly의 범위, OAuth state의 브라우저 결합, ID Token 검증 조건, Passkey의 동기화 가능성을 보완했다.
- 개념·버전: Svelte 5의 런타임 반응성, Canvas2D와 OffscreenCanvas, Kafka 4의 KRaft, 폐기된 Record/Tuple 제안, Claude 설정 로딩과 권한을 정정했다.
- 근거: 출처·입력·환경 없이 제시된 성능·비용·품질 수치를 제거했다. 외부 벤치마크와 개인 관찰, 실행하지 않은 검증 계획을 구분했다.

## 실행 검증

- `bun run check`: 오류 0, 경고 0.
- `bunx vitest run`: 3개 파일, 17개 테스트 통과.
- `bun run build`: 성공. 기존의 큰 청크 경고와 Cloudflare _routes.json 제외 규칙 43개 생략 경고는 남아 있다.
- DataLoader: `go test -race -count=20 ./dataloader/...` 통과. 배치·캐시·진행 중 중복·개별 취소·요청 취소·오류 재시도 검사.
- Ent v0.14.5 + SQLite: 수정 전 경로는 행이 실제 삭제되어 실패했고, 수정 후 DeleteOne/일괄 Delete에서 행 보존과 deleted_at을 확인했다. race 검사 통과. macOS 링커의 LC_DYSYMTAB 경고가 있었으나 테스트는 정상 종료했다.
- Node.js: prototype 병합 출력, 생성자의 객체·함수 반환, structuredClone 오류·프로토타입·순환 참조, 할인 함수의 NaN/Infinity·경계값 검사 통과.
- TypeScript 6.0.2: commonjs/node16 조합은 TS5110 재현, node16/node16 조합은 컴파일 통과.
- 65개 파일의 검토 목록 일치, 미검토 0건, published 플래그 변경 0건 확인.

재현 코드와 명령: [examples/technical-audit](../../examples/technical-audit/README.md).

## 검증의 한계

모든 코드 블록을 완전한 애플리케이션으로 실행한 것은 아니다. 외부 결제·Slack·Teams·SQS·Lambda·컴파일러·CDN 연동, Kubernetes 운영과 부하·장애 주입은 이번 실행 범위에 포함하지 않았다. 해당 글은 계약·실패 조건과 공식 자료를 대조했다. 코드의 타입 보장과 실제 업무·동시성 보장은 다르다.

기존 경험담의 개인 작업 시간, 팀 반응, 운영 사례는 원자료가 없어 독립적으로 확인할 수 없다. 사실로 새로 만들어 넣지 않았으며, n8n 비공개 초안에는 원자료 미확인 상태를 표시했다. 공개 전 경험 부분을 작성자가 확인해야 한다. 검토 완료는 모든 오류가 없다는 보증이 아니다.

## 글별 결과

`수정`에는 명확한 오류뿐 아니라 설명 범위·근거의 보완도 포함한다. 상세 공식 자료 URL은 [검토 기록 JSON](technical-audit-2026-10-12.json)의 sources와 각 글의 참고 자료에 있다.

| 글 | 결과 | 확인·수정 내용 |
|---|---|---|
| [AI 에이전트와 일할 때 다시 보게 된 테스트와 git](../../content/drafts/ai-agent-tests-and-git.md) | 수정 | 테스트 통과의 보장 범위 보완; git restore의 index 기준과 파괴적 reset 안내 수정 |
| [배치 조회와 엑셀 스트리밍에서 메모리가 남는 지점](../../content/drafts/batch-query-excel-stream-memory.md) | 수정 | 최대 ID 경계는 커밋 시점 스냅샷을 보장하지 않음을 보완 |
| [편집 훅으로 생성 코드 수정과 규칙 위반을 잡기](../../content/drafts/generated-code-edit-hooks.md) | 검토 | 개념·경계 조건·예제 형식·미실행 검증 구분 검토. 명확한 오류 미발견 |
| [gRPC 컴파일 서비스를 붙일 때 결과를 어느 버전에 저장할까](../../content/drafts/grpc-compile-service-job-state.md) | 수정 | 동일 revision의 다른 작업이 공개 결과를 덮어쓰는 경합 방지 |
| [Lambda 이미지와 영상 처리에서 작업 경계를 나누기](../../content/drafts/lambda-media-processing-pipeline.md) | 검토 | 구조·실패 조건·검증 범위 검토. 실제 외부 연동과 성능 측정은 미실행으로 명시되어 있음 |
| [Teams와 Slack 봇에서 채널 처리와 도구 실행 분리하기](../../content/drafts/llm-bot-channel-adapter-tool-execution.md) | 수정 | 대화 상태 키에 사용한 ThreadID를 수신 타입에도 추가 |
| [MSA 변경에서 에이전트의 작업 순서를 계약 중심으로 잡기](../../content/drafts/msa-agent-contract-verification.md) | 검토 | 개념·경계 조건·예제 형식·미실행 검증 구분 검토. 명확한 오류 미발견 |
| [MySQL에서 PostgreSQL로 옮길 때 SQL보다 먼저 확인할 것](../../content/drafts/mysql-postgresql-behavior-migration.md) | 검토 | 개념·예제·한계 검토 완료. 실행되지 않은 통합 검증은 결과로 취급하지 않음. |
| [주문 동기화 워커의 재시도와 누락 대사 분리하기](../../content/drafts/order-sync-worker-reconciliation.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [결제 승인과 DB 저장 사이에서 실패하면 어떻게 복구할까](../../content/drafts/payment-outbox-idempotency-recovery.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [구매와 재고 API의 일괄 처리를 멱등하게 만들기](../../content/drafts/purchase-inventory-idempotent-batch.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [스키마에서 Redis 연동 코드를 생성할 때 나눌 계층](../../content/drafts/redis-schema-go-code-generation.md) | 검토 | 개념·예제·한계 검토 완료. 실행되지 않은 통합 검증은 결과로 취급하지 않음. |
| [Redis Pub/Sub 공유 구독의 수명은 누가 소유해야 할까](../../content/drafts/redis-shared-subscription-lifecycle.md) | 검토 | 개념·예제·한계 검토 완료. 실행되지 않은 통합 검증은 결과로 취급하지 않음. |
| [규칙 기반 전처리와 ONNX 추론 API의 경계 정하기](../../content/drafts/rules-onnx-inference-api.md) | 검토 | 구조·실패 조건·검증 범위 검토. 실제 외부 연동과 성능 측정은 미실행으로 명시되어 있음 |
| [S3 저장소를 바꾸면서 기존 파일 주소 유지하기](../../content/drafts/s3-storage-migration-read-fallback.md) | 검토 | 구조·실패 조건·검증 범위 검토. 실제 외부 연동과 성능 측정은 미실행으로 명시되어 있음 |
| [Codex와 Claude의 공통 설정을 원본 하나에서 생성하기](../../content/drafts/shared-agent-config-export.md) | 검토 | 개념·경계 조건·예제 형식·미실행 검증 구분 검토. 명확한 오류 미발견 |
| [스킬 마켓플레이스의 설치 계약과 Go CLI 구조](../../content/drafts/skill-marketplace-go-cli-tui.md) | 검토 | 개념·경계 조건·예제 형식·미실행 검증 구분 검토. 명확한 오류 미발견 |
| [TypeScript 6.0과 Project Corsa: 10배 빠른 컴파일러의 기회와 위험](../../content/posts/2026-04-22-typescript-6-corsa.md) | 수정 | module 옵션 조합, deprecated/removed 혼동, global types 범위, target 기본값, codemod 범위, 벤치마크 출처 수정.; 확인되지 않은 WASM 발언·재작성 역사·프레임워크 현황 단정 제거 |
| [GraphQL vs REST 2026: 논쟁 말고, 진짜 선택 기준](../../content/posts/2026-04-24-graphql-vs-rest-2026.md) | 수정 | 근거 없는 75% 수치 제거. DataLoader 요청 범위·누락값, HTTP GET 가능성, 유한 쿼리와 문법 오류, tRPC 호출 불가능 단정 수정. |
| [이벤트 기반 아키텍처 입문: Kafka 없이 시작하는 메시지 큐 실전 패턴](../../content/posts/2026-04-27-event-driven-architecture.md) | 수정 | Redis 그룹 시작 ID로 기존 이벤트를 누락하는 예제 수정; BullMQ Cluster, Kafka KRaft, 중복 전달 설명 수정; 잘못된 JetStream API와 근거 없는 성능·도구 선택 기준 제거; Outbox 순회 중첩 방지 및 이벤트 ID·다중 발행자 한계 명시 |
| [CSR도 SSR도 아닌 Islands — 2026년 렌더링 전략 완전 정리](../../content/posts/2026-04-27-islands-architecture-server-components.md) | 수정 | SSR/hydration 및 RSC/Islands 분류 수정. use client 파일 경계와 비동기 params 수정. |
| [TypeScript 7.0 Beta: 10배 빠른 컴파일러의 실제 마이그레이션 비용](../../content/posts/2026-04-27-typescript-7-beta.md) | 수정 | 5.x→6 기본값을 7 전용 변경으로 소개한 표 수정. Beta 안정성·WASM 해결 및 개별 도구 일정의 과장 제거. |
| [AI 시대에도 변하지 않는 CS 기초](../../content/posts/2026-04-28-ai-era-cs-basics.md) | 수정 | 자료구조 복잡도의 평균·최악 조건 구분; AI 능력의 절대적 단정 제거 |
| [Go의 핵심, 고루틴과 인터페이스](../../content/posts/2026-04-28-go-goroutine-interface.md) | 수정 | 닫힌 채널의 zero-value 무한 처리 수정. pointer method set·Go 언어 버전·GOMAXPROCS 및 실행 중 취소 설명 수정. |
| [Go 리더보드 캐시 — Redis + singleflight 설계](../../content/posts/2026-04-30-go-leaderboard-redis-cache.md) | 수정 | singleflight의 프로세스 범위·context 공유, 캐시 재오염 경합 및 DB fallback 용량 한계 수정. |
| [Go GraphQL DataLoader 직접 구현하기](../../content/posts/2026-04-30-graphql-dataloader-go.md) | 수정 | fallback의 map→slice 반환 타입 오류 수정; in-flight 결과 공유로 배치 간 중복 조회 제거; 공통 fetch context를 요청 수명으로 변경하고 size dispatch 비동기화; 생성자 누락 보완, 타이머에 의존한 테스트 조건 수정; 취소 우선순위·배치 크기 상한·오류 캐시 범위 명시 |
| [JavaScript 불변성: const, Object.freeze, structuredClone, Immer](../../content/posts/2026-04-30-js-immutability.md) | 수정 | structuredClone 오류 타입·클래스 복사, React 비교·메모이제이션, 철회된 Record/Tuple 상태, 배열 복사 비용 수정. |
| [JavaScript 프로토타입 체인: __proto__부터 class까지](../../content/posts/2026-04-30-js-prototype.md) | 수정 | prototype 속성 일반화, new 시뮬레이션 반환 판정, 정적 상속 누락, 실제로 전역을 오염시키지 않는 pollution 출력 수정. |
| [[시리즈 1] n8n + Linear 도입기 — 개발팀 워크플로우를 자동화하는 첫 걸음](../../content/posts/2026-04-30-n8n-linear-series-1.md) | 수정 | 버전·self-hosting 비용과 외부 데이터 전송 범위 수정; Code 모드·트리거 payload 경로 수정; PR URL 중복키의 업데이트 누락과 고정 대기의 한계 보완; 개인 경험 원자료 미확인 표시 |
| [[시리즈 2] git 코드 임베딩 + Linear 이슈 충돌 감지 — n8n으로 연결하기](../../content/posts/2026-04-30-n8n-linear-series-2.md) | 수정 | n8n 실행 환경·권한과 Linear 이벤트 형식 수정; 문자/토큰·요청 배치·shallow git diff 및 삭제 파일 갱신 조건 보완; 확인할 수 없는 precision·소요 시간·비용 수치 제거; 유사도와 실제 충돌 판정 구분 |
| [에이전트 도구 목록과 토큰 비용: pruning, prefetch, CLI 적용 조건](../../content/posts/2026-05-11-agent-tool-list-token-efficiency.md) | 수정 | 도구 스키마 상시 전송의 조건과 캐시 구분; CLI 실행 자체와 모델 밖 prefetch 구분; 예시 YAML 형식·디렉터리 생성 보완 |
| [entgo 시작하기: ORM보다 스키마 중심 그래프 모델링으로 보기](../../content/posts/2026-05-11-entgo-series-1-getting-started.md) | 수정 | 다른 ORM을 DB-first로 일반화한 비교 수정. |
| [에이전트는 똑똑함보다 분업이 먼저다 — Managed Agents 설계에서 배운 것](../../content/posts/2026-05-14-managed-agents-division-of-labor.md) | 수정 | 프로세스 책임 분리와 멀티 에이전트를 동일시한 설명 수정; 실패 재시도 분류 및 분업 비용 보완 |
| [entgo 4편. Predicate와 Traversal로 조회 흐름을 설계하는 법](../../content/posts/2026-05-20-entgo-series-4-predicate-traversal-query.md) | 수정 | traversal 방향 설명 수정. |
| [READY 취소와 PAID 환불을 같은 취소로 다루지 않기](../../content/posts/2026-06-09-cancel-and-refund-are-different.md) | 수정 | READY의 의미 및 승인 경합 전제 누락 수정. 미지원 상태의 성공 반환 제거. 원자성·환불 멱등성·결과 불명확 한계 명시. |
| [브라우저 결제 성공만으로 주문을 확정하지 않기](../../content/posts/2026-06-09-do-not-confirm-order-from-browser-payment.md) | 수정 | CANCELLED 조기 반환이 늦은 승인의 보상 처리를 누락. 거래 ID 확인 추가. TOCTOU와 웹훅 인증 및 제공자별 정책 명시. |
| [결제 상태 변경과 메시지 발행 사이에 아웃박스를 둔 이유](../../content/posts/2026-06-09-outbox-between-db-and-queue.md) | 수정 | PUBLISHING 고착 복구 조건 및 소비자에 전달할 안정적 이벤트 ID 누락 수정. |
| [SQS consumer는 만들고 나서가 시작이다](../../content/posts/2026-06-09-sqs-consumer-after-first-implementation.md) | 수정 | 잘못된 메시지의 로그 후 삭제로 인한 유실 수정. 실제 redrive 설정·FIFO 적용 제한 명시. |
| [entgo 5편. Unique, Index, Constraint로 데이터 규칙을 코드에 남기는 법](../../content/posts/2026-06-15-entgo-unique-index-constraint.md) | 수정 | 모든 ConstraintError를 이메일 중복으로 분류하는 오류 수정. 생략된 필드 전제와 optional edge 명시. |
| [entgo 6편. Hooks와 Interceptors로 모델 변경 흐름 제어하기](../../content/posts/2026-06-16-entgo-hooks-interceptors-model-change-flow.md) | 수정 | soft delete가 삭제 builder로 계속 진행하는 오류 수정. 상태검사 경합·bulk 우회·커밋 의미·intercept 설정 명시. |
| [entgo 7편. Mixin으로 반복 필드를 줄이되 도메인을 흐리지 않기](../../content/posts/2026-07-08-entgo-mixin-domain-boundary.md) | 검토 | 개념·예제·한계 검토 완료. 실행되지 않은 통합 검증은 결과로 취급하지 않음. |
| [2026년 시니어 개발자는 코드 에디터가 된다](../../content/posts/2026-senior-as-code-editor.md) | 수정 | 의견·개인 관찰과 측정 결과 구분. 개인 경험의 원자료는 저장소에서 확인할 수 없음 |
| [AI 코드 리뷰에서 역할과 검증 근거를 나누는 방법](../../content/posts/ai-review-scope-evidence.md) | 검토 | 개념·경계 조건·예제 형식·미실행 검증 구분 검토. 명확한 오류 미발견 |
| [컨텍스트 엔지니어링, 프롬프트 튜닝 다음에 오는 것](../../content/posts/context-engineering.md) | 수정 | 지원되지 않는 .claudeignore 안내를 권한·탐색 설정 설명으로 교체; 단순 요약과 compaction, 프롬프트와 컨텍스트의 관계 수정; 근거 없는 효과와 줄 수 제한 단정 제거 |
| [AI 시대를 살아가는 개발자의 덕목](../../content/posts/developer-virtues-in-ai-era.md) | 수정 | Workers의 Node.js 호환 API 지원 설명 수정 |
| [entgo 2편. Optional과 Nillable을 헷갈리지 않는 필드 설계](../../content/posts/entgo-series-2-fields-optional-nillable.md) | 수정 | Enum의 DB 제약 보장 과장 수정, Immutable의 적용 범위 명시. |
| [entgo 3편. Edges로 1:1, 1:N, N:M 관계를 설계하는 법](../../content/posts/entgo-series-3-edges-relationship-design.md) | 수정 | Unique는 최대 cardinality이며 관계 존재를 강제하지 않음을 명시. |
| [프론트엔드 성능 최적화: 흔히 놓치는 6가지](../../content/posts/frontend-performance-optimization.md) | 수정 | React key와 렌더링 설명 수정; 근거 없는 성능 수치 제거; preload 중복 다운로드, tree shaking 설정 조건 보완; passive listener, throttle, Canvas2D/OffscreenCanvas 개념 수정 |
| [Go GraphQL 스택: ent + gqlgen + entgql로 코드 생성 중심 API 만들기](../../content/posts/go-graphql-ent-gqlgen.md) | 수정 | MutationCreate가 mutation 필드까지 생성한다는 오류 수정; cursor 성능·변경 안정성 일반화 수정; 트랜잭션 client 사용 조건과 N+1 쿼리 수 범위 보완 |
| [Go 기반 MSA 설계: gRPC, Kafka, Keycloak으로 구성하는 백엔드](../../content/posts/go-msa-architecture.md) | 수정 | REST 프로토콜·성능 일반화, Kafka 버전 설명 수정; SSO와 인가 분리, JWT 검증 조건 추가; 근거 없는 성능·리소스 수치 제거 |
| [GraphQL 입력 확장에서 누락과 null을 구분하기](../../content/posts/graphql-input-options-compatibility.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [gRPC status와 GraphQL 오류 코드를 연결하는 방법](../../content/posts/grpc-errdetails-graphql-error-mapping.md) | 수정 | 필드 실행 오류 응답에 필수 data 항목 추가. nullable 필드와 루트 null 전파 구분. |
| [하네스 엔지니어링, AI 에이전트에 고삐를 채우는 기술](../../content/posts/harness-engineering.md) | 수정 | 역할 선언과 권한 강제 구분; 하네스만으로 모델 교체·결정성을 보장한다는 단정 수정 |
| [RAG와 벡터 검색, 그리고 pgvector](../../content/posts/just-use-postgres.md) | 수정 | RAG에 벡터 검색 필수라는 오류, 음의 내적 연산자, 차원만으로 호환성 판정 및 전용 DB 기능 일반화 수정. |
| [백엔드 개발자를 위한 쿠버네티스 (1): 기본 개념과 배포 플로우](../../content/posts/k8s-series-1-basics.md) | 수정 | 컨테이너 재시작과 Pod 대체 구분. controller의 API watch 및 ReplicaSet 수 설명 수정. |
| [백엔드 개발자를 위한 쿠버네티스 (2): Helm 차트로 앱 패키징](../../content/posts/k8s-series-2-helm.md) | 수정 | dependency condition 누락과 appVersion 효과 오해 수정. 차트 예시·DB 연결·rollback 범위 명시. |
| [백엔드 개발자를 위한 쿠버네티스 (3): ArgoCD로 GitOps 자동 배포](../../content/posts/k8s-series-3-argocd.md) | 수정 | 자동 sync 시 rollback 불가와 history ID, Helm 사용 범위·namespace 전제·drift 원인 수정. |
| [Node.js 22에서 24로: 1분이면 되는 게 아닌 이유](../../content/posts/nodejs-24-upgrade-openssl35.md) | 수정 | URLPattern 전역 제공과 안정화 구분. 셸 파이프 문법 오류·util 대체의 realm 차이 수정. fs.truncate(fd)는 공식 24.0.0 EOL 근거 확인. |
| [PostgreSQL bulk upsert의 중복 키와 청크 경계](../../content/posts/postgres-bulk-upsert-dedup-chunks.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [React vs Svelte: 반응성, 성능, 생태계 비교](../../content/posts/react-vs-svelte.md) | 수정 | Svelte 5 런타임 반응성과 React 훅 설명 수정; 출처·측정 환경 없는 번들·벤치마크·생태계 수치 제거; RSC와 SSR 구분 |
| [서버리스: 개념부터 실무 활용까지](../../content/posts/serverless-overview.md) | 수정 | Lambda 환경 재사용·요금·런타임 책임, S3 이벤트 key 디코딩, HLS 시간 한계, GPU 지원과 근거 없는 성능/비용 일반화 수정. |
| [SQS와 Lambda에서 실패한 메시지만 다시 처리하기](../../content/posts/sqs-lambda-partial-batch-failure.md) | 검토 | 검토한 범위에서 개념상 오류 없음. 설계 예제와 실제 실행 결과의 범위를 구분함. |
| [랭킹을 다시 계산하는 동안 이전 결과를 계속 보여 주기](../../content/posts/versioned-ranking-active-batch.md) | 수정 | 부분 결과 노출의 전제인 분할 커밋 명시. |
| [웹 인증과 인가: Basic Auth부터 Passkey까지](../../content/posts/web-authentication-authorization.md) | 수정 | 401/403·API Key·JWT·SameSite 개념 수정; 세션 고정 방지 및 안전하지 않은 OAuth/refresh 예제를 명시적 검증 절차로 교체; Passkey 동기화와 피싱 저항성 범위 수정 |
| [테스트 코드는 왜 필요한가](../../content/posts/why-tests-matter.md) | 수정 | NaN/Infinity가 입력 검증을 통과하는 오류 수정; 테스트 보장 범위와 금액 반올림 정책 한계 명시 |
