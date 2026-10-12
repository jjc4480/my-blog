# 구현 경험과 블로그 글 연결

근거: 작성자가 2026-10-12 대화에서 제공한 GitOps·시스템 연동 기여 내역. 이 작업에서 회사 저장소의 커밋이나 클러스터 이력을 직접 확인하지 않았다. 개인 경험 문장은 제공된 범위에 한정하고 기술 설명은 공개 예제로 구분했다.

## 보강한 기존 글

| 글 | 추가한 경험 |
|---|---|
| `content/posts/2026-06-09-outbox-between-db-and-queue.md` | 결제 Outbox·멱등·보상 취소와 SQS 권한 구성의 연결 |
| `content/posts/2026-06-09-sqs-consumer-after-first-implementation.md` | 개발·운영 IRSA 분리와 소비 권한 확인 |
| `content/drafts/mysql-postgresql-behavior-migration.md` | PHP 동작 보정, 운영 연결, 개발·운영 PreSync, pooler, 개발 SSL 분리 |
| `content/drafts/order-sync-worker-reconciliation.md` | 개발 CronJob→Deployment, polling·대사·종료·교체 설정 |
| `content/drafts/llm-bot-channel-adapter-tool-execution.md` | 인증·일정 API·채널 응답과 개발 환경 배포 리소스 |
| `content/drafts/shared-agent-config-export.md` | 반복 개발·검증 절차의 공통 설정 도구화 |
| `content/drafts/skill-marketplace-go-cli-tui.md` | 스킬·훅 마켓플레이스와 Go CLI/TUI 구현 |
| `content/drafts/purchase-inventory-idempotent-batch.md` | 구매·재고·생산 문서 상태·잔량·멱등 API 구현 |

## 추가 주제 6개 배치

새 초안 4개와 기존 초안 2개로 구성한다. 모두 비공개를 유지한다.

1. `content/drafts/argocd-presync-database-migration.md`
2. `content/drafts/order-sync-worker-reconciliation.md`
3. `content/drafts/sqs-irsa-producer-consumer.md`
4. `content/drafts/llm-bot-channel-adapter-tool-execution.md`
5. `content/drafts/kustomize-base-overlay-boundaries.md`
6. `content/drafts/kubernetes-batch-failure-semantics.md`

## FDE 기준에서 설명할 수 있는 범위

- 재사용 자산: 공통 에이전트 설정, 스킬·훅, CLI/TUI 구현. 조직 전체 채택이나 절감 효과는 미확인이다.
- 문제 분해와 시스템 연동: 업무 요청부터 인증·외부 API·데이터 정합성·실행 환경까지 나누어 구현한 범위가 있다.
- 선택과 절충: 재시도와 중복, 배포 순서와 하위호환성, 공통 설정과 환경별 설정의 비용을 기술적으로 설명한다. 세 이해관계자에게 실제 설명한 경험을 증명하지는 않는다.
- 피드백 구조: 사용자·현업의 문제를 수집하고 제품 변경으로 이어간 반복 과정은 추가 자료가 필요하다. 배치 실패 알림을 제품·CX·엔지니어링 피드백 루프로 확대 해석하지 않는다.
- 조직 운영: 서비스 가격화, 채용·육성, 다중 고객 리소스 배분, CXO 의사결정 경험은 이번 자료에 없다.

향후 경험을 추가할 때는 구체적인 요청, 제약, 검토한 대안, 구현한 범위, 이후 확인한 결과를 기록한다. 기술 글에 FDE 경력 수준을 직접 주장하는 문장은 넣지 않는다.

## 검증과 표현 기준

새 글은 공식 Argo CD·Kubernetes·AWS 문서를 연결하고, 작성 경험과 공개 예제의 검증 계획을 구분했다. 가상 이미지와 명령을 실제 실행 가능한 배포 패키지로 표시하지 않았다. 신규 클러스터·AWS 연동 실험이나 성능 측정은 수행하지 않았다.

기존 기술 감사 보고서는 당시 65개 글의 검토 기록으로 유지한다. 이번에 추가한 4개 초안을 과거 감사에 포함시키지 않는다.

확인 결과: 69개 글의 frontmatter·코드 펜스, 신규 Job YAML 파싱, 비공개 초안 21개 Markdown 컴파일을 확인했다. `bun run check`는 오류·경고 0개, 기존 테스트는 17개 통과, 프로덕션 빌드는 성공했다. 공개 글 수는 44개로 유지한다. 기존의 큰 번들 및 Cloudflare 경로 제외 규칙 수 경고는 남아 있다.
