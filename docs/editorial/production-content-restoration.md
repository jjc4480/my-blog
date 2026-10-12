# 운영 콘텐츠 보존 기록

2026-10-12 신규 6편 게시를 준비하면서 운영 사이트와 Git 저장소의 차이를 확인했다. GitHub main과 로컬 HEAD는 `2d73f6a`였지만, 운영 사이트에는 이후 작성한 글이 포함돼 있었다. 기존 글을 제거하지 않고 배포하기 위해 운영 페이지의 본문과 배포된 JavaScript의 게시 메타데이터를 읽어 복원했다.

## 복원 범위

- 운영 사이트: `https://jcjang-blog.pages.dev`
- 기존 공개 글: 38편
- 본문이 이미 일치한 21편은 기존 Markdown 본문을 유지했다.
- 17편은 공개 HTML을 Markdown으로 변환했다. 이 중 14편은 로컬에 원본 파일이 없었다.
- 메타데이터는 운영 배포의 제목·날짜·카테고리·태그·시리즈·공개 상태를 반영했다.
- 공개 HTML에서 복원한 파일은 원래 Markdown의 바이트 단위 복원이 아니다. 코드 블록과 표, 링크, 문단 내용을 보존하고 빌드 후 결과를 비교했다.
- 앱 소스와 Cloudflare 설정은 변경하지 않았다.

## 검증

새 빌드의 기존 글 38편을 운영 HTML과 비교했다. 본문 텍스트는 공백을 정규화해 비교했으며, 코드 블록 텍스트·링크 URL·이미지 src와 alt는 각각 목록으로 비교했다. 38편 모두 차이가 없었다.

## HTML에서 복원한 글

- [entgo 7편. Mixin으로 반복 필드를 줄이되 도메인을 흐리지 않기](../../content/posts/2026-07-08-entgo-mixin-domain-boundary.md)
- [결제 상태 변경과 메시지 발행 사이에 아웃박스를 둔 이유](../../content/posts/2026-06-09-outbox-between-db-and-queue.md)
- [entgo 5편. Unique, Index, Constraint로 데이터 규칙을 코드에 남기는 법](../../content/posts/2026-06-15-entgo-unique-index-constraint.md)
- [READY 취소와 PAID 환불을 같은 취소로 다루지 않기](../../content/posts/2026-06-09-cancel-and-refund-are-different.md)
- [SQS consumer는 만들고 나서가 시작이다](../../content/posts/2026-06-09-sqs-consumer-after-first-implementation.md)
- [entgo 6편. Hooks와 Interceptors로 모델 변경 흐름 제어하기](../../content/posts/2026-06-16-entgo-hooks-interceptors-model-change-flow.md)
- [테스트 코드는 왜 필요한가](../../content/posts/why-tests-matter.md)
- [에이전트는 똑똑함보다 분업이 먼저다 — Managed Agents 설계에서 배운 것](../../content/posts/2026-05-14-managed-agents-division-of-labor.md)
- [entgo 2편. Optional과 Nillable을 헷갈리지 않는 필드 설계](../../content/posts/entgo-series-2-fields-optional-nillable.md)
- [브라우저 결제 성공만으로 주문을 확정하지 않기](../../content/posts/2026-06-09-do-not-confirm-order-from-browser-payment.md)
- [entgo 4편. Predicate와 Traversal로 조회 흐름을 설계하는 법](../../content/posts/2026-05-20-entgo-series-4-predicate-traversal-query.md)
- [entgo 3편. Edges로 1:1, 1:N, N:M 관계를 설계하는 법](../../content/posts/entgo-series-3-edges-relationship-design.md)
- [Go GraphQL DataLoader 직접 구현하기](../../content/posts/2026-04-30-graphql-dataloader-go.md)
- [entgo 시작하기: ORM보다 스키마 중심 그래프 모델링으로 보기](../../content/posts/2026-05-11-entgo-series-1-getting-started.md)
- [Go 리더보드 캐시 — Redis + singleflight 설계](../../content/posts/2026-04-30-go-leaderboard-redis-cache.md)
- [에이전트 비용은 프롬프트보다 도구 목록에서 터진다 — 토큰 효율화 실전 패턴](../../content/posts/2026-05-11-agent-tool-list-token-efficiency.md)
- [Node.js 22에서 24로: 1분이면 되는 게 아닌 이유](../../content/posts/nodejs-24-upgrade-openssl35.md)
