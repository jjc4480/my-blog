---
title: "React vs Svelte: 반응성, 성능, 생태계 비교"
date: "2026-04-15T00:00:00.000Z"
description: "React 19와 Svelte 5를 반응성 모델, 컴포넌트 작성 방식, 런타임 성능, 생태계 네 가지 축으로 비교한다."
tags: ["react", "svelte", "frontend", "comparison"]
slug: "react-vs-svelte"
category: "frontend"
published: true
---

프론트엔드 프레임워크를 고를 때 "뭐가 더 좋아?"라고 묻는 건 의미가 없다. "이 프로젝트에서 뭐가 더 맞아?"가 맞는 질문이다. React은 2013년부터 쌓아온 거대한 생태계가 있고, Svelte는 컴파일러 기반이라 접근 자체가 다르다. 둘 다 써보면서 느낀 점을 정리해봤다.

## 반응성 모델

상태가 바뀌었을 때 화면을 어떻게 다시 그릴까? React과 Svelte는 정반대의 방식을 택했다.

### React: 런타임에서 해결한다

React은 상태가 변하면 컴포넌트 함수를 통째로 다시 돌린다. 이전 화면과 새 화면을 비교해서 바뀐 부분만 반영하는데, 이걸 가상 DOM 방식이라고 부른다.

```jsx
import { useState, useEffect, useMemo } from 'react'

function Counter() {
  const [count, setCount] = useState(0)
  const doubled = useMemo(() => count * 2, [count])

  useEffect(() => {
    console.log(`count: ${count}`)
    return () => console.log('cleanup')
  }, [count])

  return (
    <div>
      <p>Count: {count}</p>
      <p>Doubled: {doubled}</p>
      <button onClick={() => setCount(count + 1)}>+1</button>
    </div>
  )
}
```

`useState`는 상태를 저장하며 의존성 배열을 받지 않는다. 파생값은 렌더링 중 계산할 수 있다. `useMemo`는 비싼 계산 등을 캐시하는 선택적 최적화다. `useEffect`와 `useMemo`의 의존성에는 콜백에서 읽는 반응형 값을 포함해야 한다.

### Svelte 5: 컴파일러가 해결한다

Svelte는 컴포넌트를 DOM 갱신 코드로 컴파일한다. Svelte 5의 runes는 런타임 반응성 추적을 사용하며, `$derived`와 `$effect`에서 동기적으로 읽은 값이 의존성이 된다. 반응성을 전부 빌드 시점에 결정하는 구조는 아니다.

```svelte
<script>
  let count = $state(0)
  let doubled = $derived(count * 2)

  $effect(() => {
    console.log(`count: ${count}`)
    return () => console.log('cleanup')
  })
</script>

<div>
  <p>Count: {count}</p>
  <p>Doubled: {doubled}</p>
  <button onclick={() => count++}>+1</button>
</div>
```

`$state`로 선언한 변수는 그냥 `count++`로 바꾸면 된다. `$derived`는 어떤 값에 의존하는지 알아서 추적한다. `$effect`도 마찬가지. "이 값이 바뀔 때"를 직접 적어줄 필요가 없어서 편하다.

### 핵심 차이

| | React 19 | Svelte 5 |
|---|---|---|
| 갱신 구조 | 렌더링과 재조정 | 컴파일된 코드와 런타임 반응성 추적 |
| 상태 변경 | `setState(newVal)` | `val = newVal` |
| 파생값 | 렌더링 중 계산, 필요하면 `useMemo` | `$derived(expr)` |
| 부수 동작 | `useEffect(fn, deps)` | `$effect(fn)`, 자동 추적 |
| 가상 DOM | 사용 | 없음 |
| 의존성 관리 | 수동 (배열) | 자동 |

React의 훅은 강력하지만, "올바르게 쓰기"가 어렵다. 의존성 배열 관리, 값이 예전 것으로 잡히는 문제, 불필요한 다시 그리기를 막기 위한 최적화 코드. 이런 것들이 React 코드의 상당 부분을 차지한다. 비즈니스 로직이 아니라 프레임워크를 달래는 코드라는 거다.

Svelte 5는 의존성을 런타임에서 추적한다. 개발자가 의존 관계를 직접 적을 필요가 없으니 실수할 여지도 줄어든다. 대신 "컴파일러가 내 코드를 어떻게 바꾸는지" 이해해야 하는 부분은 있다.

## 컴포넌트 작성 체감 차이

같은 걸 만들 때 코드가 얼마나 다른지 보자.

### 사용자 카드 컴포넌트

**React:**

```jsx
import { useState } from 'react'

function UserCard({ name, email, role }) {
  const [expanded, setExpanded] = useState(false)

  return (
    <div className="card">
      <h2>{name}</h2>
      <p>{email}</p>
      {expanded && <p className="role">{role}</p>}
      <button onClick={() => setExpanded(!expanded)}>
        {expanded ? '접기' : '펼치기'}
      </button>
    </div>
  )
}
```

**Svelte 5:**

```svelte
<script>
  let { name, email, role } = $props()
  let expanded = $state(false)
</script>

<div class="card">
  <h2>{name}</h2>
  <p>{email}</p>
  {#if expanded}
    <p class="role">{role}</p>
  {/if}
  <button onclick={() => expanded = !expanded}>
    {expanded ? '접기' : '펼치기'}
  </button>
</div>

<style>
  .card { padding: 1rem; border-radius: 8px; }
  .role { color: gray; }
</style>
```

**JSX vs 템플릿.** React은 JavaScript 안에 HTML을 쓴다(JSX). `className`, `htmlFor` 같은 React 전용 속성명을 써야 하고, 조건부 렌더링은 삼항 연산자나 `&&`로 처리한다. Svelte는 HTML 안에 JavaScript를 쓴다. `class`, `for`를 그대로 쓰고, `{#if}`/`{#each}` 같은 블록 문법으로 분기한다.

**스타일 격리.** Svelte는 `<style>` 블록에 쓴 CSS가 해당 컴포넌트에만 자동으로 적용된다. 별도 라이브러리나 설정이 필요 없다. React은 CSS가 다른 컴포넌트에 영향을 주지 않도록 하는 방법을 직접 골라야 한다.

**Props.** React은 함수 매개변수로 받고, Svelte 5는 `$props()` rune으로 구조분해한다. 큰 차이는 아니다.

### 보일러플레이트

리스트 렌더링에서 차이가 좀 더 드러난다.

```jsx
// React
function UserList({ users }) {
  return (
    <ul>
      {users.map(user => (
        <li key={user.id}>
          <UserCard {...user} />
        </li>
      ))}
    </ul>
  )
}
```

```svelte
<!-- Svelte 5 -->
<script>
  let { users } = $props()
</script>

<ul>
  {#each users as user (user.id)}
    <li><UserCard {...user} /></li>
  {/each}
</ul>
```

React의 리스트는 `map` 등으로 생성할 수 있다. `key`는 항목의 동일성을 식별한다. Svelte의 keyed each도 같은 목적으로 키를 사용한다.

코드량은 기능과 작성 방식에 따라 달라진다.

### 학습 곡선

React이 더 어려운 이유가 있다.

- JSX 문법이 HTML과 미묘하게 다르다 (`className`, self-closing 태그 등)
- 훅에는 지켜야 할 규칙이 있다. 조건문이나 반복문 안에서 훅을 호출하면 안 된다.
- 객체나 배열을 직접 수정하면 화면이 안 바뀐다. 항상 새 객체를 만들어서 넣어줘야 한다.
- 외부 라이브러리 선택 부담이 크다. 라우터, 상태관리, 폼 처리 등 직접 골라야 한다.

Svelte는 일반 HTML/CSS/JS에 가까워서, 웹 기초가 있으면 금방 익숙해진다. `$state`, `$derived` 같은 rune 문법만 익히면 대부분의 패턴을 다룰 수 있다. 애니메이션, 트랜지션, 스토어가 기본 포함이라 "뭘 깔아야 하지?" 고민이 적다.

## 번들 크기와 런타임 성능

React과 Svelte 5 모두 브라우저에서 실행되는 런타임 코드가 있다. Svelte는 컴포넌트를 직접 DOM을 갱신하는 코드로 컴파일하며, React은 렌더링 결과를 재조정한다.

번들 크기는 버전, 라우팅, 의존성, 코드 분할과 압축 방식에 따라 달라진다. 같은 기능을 구현한 production build에서 초기 경로의 전송량과 후속 청크를 구분해 비교해야 한다. 이 글에서는 비교 실험을 수행하지 않았으므로 성능 수치를 제시하지 않는다.

React Compiler는 별도 설정을 통해 메모이제이션을 자동화할 수 있다. Server Components는 해당 컴포넌트의 코드를 클라이언트 번들에서 제외할 수 있지만, HTML을 생성하는 SSR과 같은 개념은 아니다. 감소량은 서버·클라이언트 컴포넌트 경계에 따라 달라진다.

성능을 비교하려면 데이터 크기, 기기, 브라우저, 빌드 설정을 고정하고 초기 로딩과 사용자 동작을 각각 측정해야 한다.

## 생태계

생태계도 중요하다. 필요한 라이브러리가 없으면 직접 만들어야 하니까.

### 비교 기준

사용할 SDK와 UI 라이브러리의 지원 버전, 접근성, 유지보수 상태를 확인한다. 다운로드 수나 저장소 별 수만으로 프로젝트 적합성을 판단하지 않는다.

### 메타 프레임워크: Next.js vs SvelteKit

풀스택으로 확장하면 이렇게 된다.

| 기능 | Next.js | SvelteKit |
|---|---|---|
| 서버 렌더링(SSR) | App Router + RSC | 지원 |
| 정적 생성(SSG) | 지원 | 지원 |
| 페이지별 자동 갱신 | 지원 | 부분 지원 |
| 파일 기반 라우팅 | 지원 | 지원 |
| API Routes | 지원 | 지원 |
| 이미지 최적화 | 내장 | 직접 설정 |
| 배포 | Vercel 최적화 | 어댑터 기반 (범용) |
| 번들 크기 | 앱별 측정 필요 | 앱별 측정 필요 |

Next.js는 Vercel 플랫폼과의 통합이 강점이다. 배포, 미리보기, 서버 실행이 매끄럽게 연결된다. 서버 컴포넌트로 브라우저에 보내는 코드도 줄일 수 있다. 단, Vercel이 아닌 환경에서는 일부 기능이 제한된다.

SvelteKit은 어댑터 시스템 덕분에 Cloudflare, Vercel, Node 등 어디에나 배포할 수 있다. 특정 플랫폼에 종속되지 않는다. 번들 크기는 앱 구성에 따라 달라진다. 다만 이미지 최적화나 페이지 자동 갱신 같은 기능은 직접 설정해야 한다.

### UI 컴포넌트 라이브러리

**React:** shadcn/ui, Radix UI, MUI, Ant Design, Chakra UI, Headless UI, Mantine, React Aria. 선택지가 넘친다.

**Svelte:** shadcn-svelte(shadcn/ui 포팅), Skeleton UI, Flowbite-Svelte. 빠르게 늘고 있긴 한데 React에 비하면 아직 적다. Tailwind 기반의 DaisyUI처럼 프레임워크에 구애받지 않는 라이브러리를 쓰는 것도 방법이다.

### 상태관리

| | React | Svelte |
|---|---|---|
| 내장 | useState, useReducer, Context | `$state`, stores |
| 서드파티 | Zustand, Redux Toolkit, Jotai | 대부분 내장으로 충분 |
| 서버 상태 | TanStack Query, SWR | TanStack Query (Svelte 버전) |

Svelte는 상태관리 라이브러리를 따로 고를 필요가 거의 없다. `$state`와 내장 store로 대부분의 패턴을 커버할 수 있다. React은 Context API만으로는 부족한 경우가 많아서 Zustand 같은 서드파티에 의존하게 된다. React은 "원하는 도구를 고를 자유"가 있고, Svelte는 "고를 필요가 없는 편리함"이 있다.

## 어떤 상황에서 어느 쪽이 맞는가

| 상황 | 추천 | 이유 |
|---|---|---|
| 대규모 팀, 엔터프라이즈 | React | 검증된 패턴, 풍부한 생태계, 레퍼런스 |
| 복잡한 서드파티 통합 | React | 대부분의 서비스가 React SDK를 먼저 제공 |
| 성능 민감한 마케팅/랜딩 | Svelte | 작은 번들, 빠른 반응 속도, 웹 성능 지표 유리 |
| 소규모 팀, 1인 개발 | Svelte | 보일러플레이트 적고, 빌트인 기능 풍부 |
| 다른 사이트에 삽입하는 위젯 | Svelte | 컴파일된 컴포넌트와 필요한 런타임만 포함하도록 구성 가능 |
| 새 프로젝트, 개발 편의성 우선 | Svelte | 간결한 코드, 빠른 프로토타이핑 |
| Next.js RSC가 필요한 경우 | React | SvelteKit에 아직 동등한 기능 없음 |

개인적으로 Svelte를 한 번이라도 써보면 `$state`와 `$derived`의 편리함을 잊기 어렵다. React에서 의존성 배열이랑 씨름하다가 오면 "원래 이렇게 간단한 거였어?" 싶다. 반대로 React의 명시적인 흐름과 거대한 생태계에 익숙한 사람한테는 Svelte가 오히려 불안할 수도 있고. 결국 프로젝트 상황에 맞는 걸 고르면 되는 거다.

## 참고 자료

- [js-framework-benchmark](https://github.com/krausest/js-framework-benchmark): 프레임워크별 런타임 성능 벤치마크
- [Svelte vs React: A Technical Comparison](https://manuelsanchezdev.com/blog/svelte-react-comparison/): 반응성 모델 상세 비교
- [SvelteKit vs Next.js (Better Stack)](https://betterstack.com/community/guides/scaling-nodejs/sveltekit-vs-nextjs/): 메타 프레임워크 비교
- [npmtrends: react vs svelte](https://npmtrends.com/react-vs-svelte): npm 다운로드 추이

- [Svelte 5의 런타임 의존성 추적](https://svelte.dev/docs/svelte/$derived)
- [React useMemo](https://react.dev/reference/react/useMemo)
