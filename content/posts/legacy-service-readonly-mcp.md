---
title: "레거시 PHP 서비스에 읽기 전용 MCP를 붙인 구조"
date: "2026-12-11"
published: true
category: "ai"
tags: ["ai-agent", "mcp", "typescript", "architecture", "legacy"]
description: "업무 로직은 서버에 두고, 개발자 PC의 stdio MCP는 전용 조회 API만 호출하게 만든 구조와 환경 분리, 읽기 전용 경계, 테스트 방법을 정리한다."
slug: "legacy-service-readonly-mcp"
series: "레거시 서비스에 MCP 붙이기"
seriesOrder: 1
---

## 배경

오래 운영한 PHP 웹 서비스를 다른 사람에게 넘길 준비를 하고 있었다. 여러 업무의 데이터가 많은 테이블에 흩어져 있고, 테이블 사이의 관계는 코드를 읽어야 알 수 있었다. 문의가 들어오면 "이 주문의 결제는 어디까지 진행됐나"를 확인하려고 관리자 화면 여러 개와 DB를 오가야 했다.

인수인계 문서를 쓰는 것만으로는 부족했다. 문서를 읽은 사람이 실제 데이터를 같은 방식으로 따라가 볼 수 있어야 했다. 그래서 AI 에이전트(Claude Code, Codex 등)가 업무 데이터를 조회하고 연결 관계를 따라갈 수 있도록 MCP 서버를 만들었다.

이 글은 그 MCP의 기본 구조를 다룬다. 인증 방식을 정한 과정은 다음 편에서 다룬다.

## 업무 로직은 서버에 두고, MCP는 얇게

처음 정한 원칙은 "MCP가 DB에 직접 붙지 않는다"였다.

```text
MCP 클라이언트 (Claude Code, Codex 등)
  → 개발자 PC의 MCP 서버 (TypeScript, stdio)
    → 서비스의 전용 조회 API (HTTPS)
      → 호출자 권한·조회 범위 검사
        → 업무 조회 서비스 → DB
```

MCP 서버는 개발자 PC에서 stdio로 실행하는 TypeScript 프로세스다. 하는 일은 도구 입력 검증, API 호출, 응답 형식 검증뿐이다. "결제 완료로 볼 수 있는가", "이 회원이 이 주문을 볼 수 있는가" 같은 판단은 모두 서비스 쪽 PHP 코드에 둔다.

이렇게 나눈 이유는 세 가지다.

- **업무 규칙을 한 곳에 둔다.** 결제 상태 해석은 기존 PHP 코드에 이미 있다. MCP 쪽에서 SQL로 다시 해석하면 규칙이 두 군데로 갈라지고, 언젠가 둘이 다른 답을 낸다.
- **DB 자격증명을 개발자 PC에 두지 않는다.** PC에는 조회 API용 토큰만 둔다. DB 비밀번호나 결제사 인증값은 MCP 설정에 복제하지 않는다.
- **권한 검사를 서버가 한다.** 입력으로 받은 회원 번호나 관리자 번호를 호출 주체로 믿지 않는다. 토큰으로 관리자를 찾고, 호출할 때마다 그 관리자의 현재 등급과 메뉴 권한을 다시 확인한다.

기존 외부용 API는 용도와 인증 방식이 달라서 그대로 쓰지 않았다. 관리자 권한을 기준으로 조회 범위를 정하는 MCP 전용 조회 API를 따로 만들었다.

## 도구는 조회만 등록한다

등록한 도구는 모두 조회용이다. 주문 찾기·조회·연결 추적, 회원 조회, 외부 연동 이력 조회, 스키마 조회 등이다. 쓰기 도구는 만들지 않았고, 만들더라도 기본으로는 등록하지 않는다.

MCP 도구에는 annotation을 붙일 수 있다. 모든 도구에 읽기 전용 표시를 붙였다.

```typescript
const annotations = {
  readOnlyHint: true,
  destructiveHint: false,
  idempotentHint: true,
  openWorldHint: false,
};

server.registerTool("order_get", {
  description: "주문 키로 주문 상품별 상태와 저장된 금액을 조회한다.",
  inputSchema: z.object({ order_key: orderKeySchema }).strict(),
  outputSchema: orderResponseSchema,
  annotations,
}, async ({ order_key }) => toResult(await api.request("order_get", order_key)));
```

annotation은 클라이언트에게 주는 힌트일 뿐 권한 장치가 아니다. 그래서 테스트에서 "등록된 도구 목록이 정확히 이 목록과 같다"와 "모든 도구가 읽기 전용 표시를 갖는다"를 함께 검사했다. 누가 실수로 쓰기 도구를 추가하면 테스트가 실패한다. 실제로 데이터를 바꾸지 못하게 막는 것은 서버 쪽 조회 API다. 이 API에는 조회 동작만 있다.

나중에 쓰기가 필요해지면 일반적인 "필드 수정" 도구가 아니라 업무 명령 단위로 미리보기(preview)와 적용(apply)을 나눠 추가하기로 했다. 미리보기는 대상, 현재 상태, 바뀔 상태, 외부 호출 여부를 보여 주기만 한다. 적용은 서버가 현재 상태를 다시 확인하고 요청 식별자로 중복 실행을 막는다. 취소나 환불처럼 결제사와 재고, 고객 알림까지 이어지는 동작은 이 방식으로도 옮기지 않는다.

## 관측한 값, 계산한 값, 확인하지 못한 값

조회 응답을 설계할 때 가장 신경 쓴 부분이다. 에이전트는 응답을 그대로 믿고 결론을 낸다. "외부 API 요청 상태가 1이다"를 "상대 서비스가 반영했다"로 읽으면 틀린 답을 낸다.

그래서 응답에서 세 가지를 구분했다.

- 관측한 값: DB에 저장된 상태와 금액
- 계산한 값: 조회 시점의 계약 단가로 계산한 예상 금액 같은 것. 사용한 기준과 조회 시각을 함께 준다.
- 확인하지 못한 항목: 외부 서비스의 실제 반영 여부처럼 이 서비스가 알 수 없는 것

도구 설명에도 같은 원칙을 적었다. 예를 들어 웹훅 이력 조회 도구는 "요청 상태와 웹훅 HTTP 상태를 따로 보여 준다. HTTP 200은 수신자가 처리를 끝냈다는 뜻이 아니다"라고 설명한다.

## 환경은 프로세스마다 고정한다

조회 대상은 sandbox, 운영, 로컬 세 가지다. 실수로 운영 데이터를 조회하는 일을 줄이려고 다음 규칙을 두었다.

- 기본 환경은 sandbox다.
- 운영 조회는 환경 변수로 운영을 고르고, 확인 변수도 따로 켜야 시작된다.
- 환경은 프로세스마다 고정한다. sandbox와 운영을 같이 보려면 MCP 프로세스를 두 개 띄운다.

```typescript
export function loadConfig(env: NodeJS.ProcessEnv): Config {
  const environment = environmentSchema.parse(env.APP_MCP_ENV ?? "sandbox");
  if (environment === "prod" && env.APP_MCP_PROD_READ_ACK !== "true") {
    throw new Error("Production reads require APP_MCP_PROD_READ_ACK=true.");
  }

  const url = new URL(env.APP_MCP_ENDPOINT ?? DEFAULT_ENDPOINTS[environment]);
  const expectedHost = environment === "sandbox" ? "sandbox.example.com" : "example.com";
  const remoteOk = url.protocol === "https:" && url.hostname === expectedHost && url.port === "";
  const localOk = url.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname);

  // 사용자 정보, 쿼리, fragment, 다른 경로가 붙은 주소는 모두 거부한다
  if ((environment === "local" ? !localOk : !remoteOk)
      || url.username || url.password || url.search || url.hash
      || url.pathname !== "/api/mcp") {
    throw new Error("APP_MCP_ENDPOINT does not match the selected environment.");
  }
  // ...
}
```

호스트 검사는 정확히 일치하는 이름만 허용한다. `sandbox.example.com.attacker.net` 같은 비슷한 도메인이나 `https://user@host` 형태도 시작 단계에서 거부한다. HTTP redirect도 따르지 않는다(`redirect: "error"`). redirect를 따르면 토큰이 담긴 요청이 다른 주소로 갈 수 있기 때문이다.

환경 확인은 서버에서 한 번 더 한다. 요청마다 클라이언트가 선택한 환경을 헤더로 보내고, 서버는 자기 실행 환경과 맞지 않으면 거부한다. 클라이언트에서 거부하는 것은 실수를 줄이는 장치일 뿐이고, 권한은 서버가 판단한다.

## stdout은 프로토콜 전용

stdio MCP는 stdout으로 JSON-RPC 메시지를 주고받는다. 여기에 로그 한 줄만 섞여도 클라이언트가 메시지를 파싱하지 못한다. 그래서 로그와 오류는 모두 stderr로 보냈다.

오류 메시지도 정리했다. 시작할 때 설정 오류는 원인을 알려 주되, 그 밖의 예외는 원문을 출력하지 않는다. 예외 메시지에 토큰이나 요청 주소가 들어 있을 수 있기 때문이다.

```typescript
try {
  const config = loadConfig(process.env);
  serveStdio(() => createServer(new ServiceApi(config)));
} catch (error) {
  // 이 파일에서 만든 설정 오류만 그대로 보여 준다
  const isConfigError = error instanceof Error && error.message.startsWith("APP_MCP_");
  console.error(isConfigError ? error.message : "MCP initialization failed. Check the local configuration.");
  process.exitCode = 1;
}
```

API 오류도 서버가 준 오류 코드를 미리 정한 한국어 안내로 바꿔서 돌려준다. 알 수 없는 코드는 "설정과 배포 상태를 확인해 주세요" 하나로 묶었다. 응답 본문은 크기 상한(1MB)을 두고 읽고, 응답 스키마 검증에 실패하면 내용을 넘기지 않는다.

## 테스트는 세 겹으로

MCP 서버는 프로토콜, API 호출, 프로세스 실행이 모두 맞아야 동작한다. 각각 따로 테스트했다.

**메모리 transport로 프로토콜 검사.** SDK의 `InMemoryTransport`로 클라이언트와 서버를 같은 프로세스에서 연결한다. 도구 목록, 입력 검증, 결과 형식, 오류 응답을 빠르게 확인할 수 있다. API 호출은 `fetch`를 주입받게 만들어 테스트용 함수로 바꾼다.

```typescript
const api = new ServiceApi(config, async (input) => {
  const action = new URL(String(input)).searchParams.get("action");
  return Response.json(fixtures[action]);
});
const server = createServer(api);
const client = new Client({ name: "test", version: "1" });
const [a, b] = InMemoryTransport.createLinkedPair();
await Promise.all([server.connect(a), client.connect(b)]);

const { tools } = await client.listTools();
assert.deepEqual(tools.map(t => t.name).sort(), EXPECTED_READ_TOOLS);
for (const tool of tools) {
  assert.equal(tool.annotations?.readOnlyHint, true);
}
```

**mock HTTP로 API 오류 검사.** 인증 실패, 403, timeout, 5xx, 너무 큰 응답, 스키마가 다른 응답을 각각 만들어 안내 메시지가 맞게 나오는지 확인했다.

**실제 stdio 자식 프로세스.** 마지막으로 `StdioClientTransport`로 MCP 서버를 실제 자식 프로세스로 띄운다. 로컬 HTTP 서버를 API 대신 세워 두고 도구를 호출한다. 이 테스트에서 확인하는 것은 두 가지다. stdout에 프로토콜 외의 출력이 섞이지 않는지, 그리고 stderr에 토큰이 나오지 않는지다. 메모리 transport 테스트로는 이 두 가지를 잡을 수 없다.

여기에 서비스 쪽 PHP 조회 API를 로컬에서 띄우고, 격리한 SQLite와 PostgreSQL로 실제 조회 계약을 검사하는 테스트를 더했다. 서로 다른 조직이나 회원의 데이터가 섞이지 않는지, 부분 취소나 묶음 결제가 맞게 해석되는지가 주로 이 단계에서 드러났다.

## 정리

- MCP 서버는 얇게 만들고, 업무 규칙과 권한 판단은 서비스 쪽 API에 둔다. DB 자격증명은 개발자 PC에 두지 않는다.
- 도구는 조회만 등록하고, 등록 목록과 읽기 전용 표시를 테스트로 고정한다. 실제로 막는 것은 서버 API다.
- 응답에서 관측값, 계산값, 확인하지 못한 항목을 구분해야 에이전트가 잘못된 결론을 덜 낸다.
- 환경은 기본 sandbox로 두고, 운영은 명시적으로 골라야 열리게 한다. 호스트는 정확히 일치하는 이름만 허용하고 redirect를 따르지 않는다.
- stdio MCP에서 stdout은 프로토콜 전용이다. 로그와 오류는 stderr로 보내고, 예외 원문은 노출하지 않는다.
- 테스트는 메모리 transport, mock HTTP, 실제 자식 프로세스로 나눠서 각각 다른 문제를 잡는다.

다음 편에서는 이 MCP를 원격 서버로 옮기고 OAuth까지 붙였다가 다시 걷어낸 과정을 다룬다.
