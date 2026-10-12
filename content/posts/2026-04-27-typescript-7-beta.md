---
title: "TypeScript 7.0 Beta: 10배 빠른 컴파일러의 실제 마이그레이션 비용"
date: "2026-04-27"
published: true
category: "language"
tags: ["TypeScript", "JavaScript", "compiler", "migration"]
description: "TypeScript 7.0 Beta — Go 기반 컴파일러, 10배 빠름. 마이그레이션 비용 정리."
---

2026년 4월 21일 Microsoft가 TypeScript 7.0 Beta를 공개했다. Project Corsa — Go 포팅 결과물이다.

6.0과의 호환성을 목표로 한 포트다. 이 글은 2026년 4월 Beta 발표 시점의 내용이며 이후 stable 릴리스 현황은 별도로 확인해야 한다.

## 설치와 실행

```bash
npm install -D @typescript/native-preview@beta
npx tsgo --project tsconfig.json
```

6.0 병렬 실행: `npm install -D typescript@npm:@typescript/typescript6`

VS Code에서는 `TypeScript Native Preview` 확장 설치 시 Language Server도 Go 기반으로 동작한다.

## 병렬화: --checkers와 --builders

```bash
npx tsgo --checkers 8
npx tsgo --builders 4 --checkers 4
npx tsgo --singleThreaded
```

## tsconfig: 5.x에서 6.0·7.0으로 바뀐 기본값

| 옵션 | 5.x 기본값 | 6.0·7.0 |
|---|---|---|
| `strict` | `false` | `true` |
| `module` | `commonjs` | `esnext` |
| `noUncheckedSideEffectImports` | `false` | `true` |
| `rootDir` | (자동 감지) | `./` |
| `types` | visible @types 자동 포함 | `[]` |

`types: []` 변경으로 `@types/*` 패키지를 명시해야 한다:

```json
{ "compilerOptions": { "types": ["node", "jest"] } }
```

## Hard Error로 바뀐 deprecated 옵션들

`module: "amd"`, `moduleResolution: "node"`, `target: "es5"`, `baseUrl` 등이 컴파일 에러로 변경됐다.

`baseUrl` 마이그레이션:

```json
// Before
{ "compilerOptions": { "baseUrl": "./", "paths": { "@/*": ["src/*"] } } }

// After
{ "compilerOptions": { "paths": { "@/*": ["./src/*"] } } }
```

## 마이그레이션 체크리스트

```bash
npx tsc --noEmit 2>&1 | grep -i "deprecated"

npm install -D @typescript/native-preview@beta
npx tsc --noEmit > tsc-output.txt 2>&1
npx tsgo --noEmit > tsgo-output.txt 2>&1
diff tsc-output.txt tsgo-output.txt
```

## 프로덕션에 써도 되나?

Beta 발표는 production-ready에 가깝다고 설명하지만 stable 릴리스와 동일한 보장은 아니다. 프로젝트의 진단·출력·사용 도구를 함께 비교해야 한다.

[6.0 포스트](/blog/2026-04-22-typescript-6-corsa)에서 제기한 리스크 중 Beta 시점에서 달라진 것과 아직 남은 것을 정리한다.

**별도 확인이 필요한 것:** 네이티브 CLI 결과만으로 브라우저/WASM의 성능 문제가 해결됐다고 판단할 수 없다. 대형 코드베이스 검증도 모든 프로그램의 동작 일치를 증명하지는 않는다.

**아직 남은 것:** programmatic API 미완성. 안정적인 programmatic API는 발표 시점에 7.1로 계획돼 있었다. ts-node, ts-jest, typescript-eslint 등 개별 도구의 대응 시점은 해당 릴리스에서 확인한다. 내부 컴파일러 API에 의존하는 커스텀 트랜스포머나 빌드 플러그인을 쓰는 프로젝트는 7.1 이후까지 전환을 미루는 게 낫다.

---

## 참고 자료

- [Announcing TypeScript 7.0 Beta — Microsoft DevBlogs](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0-beta/)
- [typescript-go CHANGES.md](https://github.com/microsoft/typescript-go/blob/main/CHANGES.md)
