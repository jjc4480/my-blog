# 기술 글 검증 예제

합성 입력만 사용한다. 블로그 전체의 코드 실행 검증이 아니라 이번 검토에서 수정한 동작의 재현 예제다.

저장소 루트에서:

```sh
node examples/technical-audit/javascript.mjs
node examples/technical-audit/typescript-config.mjs
```

DataLoader:

```sh
cd examples/technical-audit
go test -race -count=20 ./dataloader/...
```

`loader.go`는 글의 LoaderConfig/Load/dispatch 코드 블록을 추출한 것이다. 테스트는 배치, 완료 캐시, 진행 중 중복 조회, 호출자 취소, 요청 취소, fetch 오류 후 재시도를 다룬다. 엄격한 배치 크기 상한, panic 복구, DB/GraphQL 연동과 메모리 상한은 다루지 않는다.

Ent soft delete (C 컴파일러와 SQLite 드라이버 빌드 환경 필요):

```sh
cd examples/technical-audit/ent-soft-delete
go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
go test -mod=mod -race -v ./...
```

Ent v0.14.5, go-sqlite3 v1.14.32로 DeleteOne/일괄 Delete 후 실제 행 보존과 deleted_at 조건 조회를 검사한다. 글의 softDeleteHook을 사용한다. `Client().Mutate`를 이전 방식인 `next.Mutate`로 바꾸면 첫 삭제 후 행 수가 1이 되어 실패한다. Interceptor 통합과 PostgreSQL 동시성은 이 테스트 범위가 아니다.

2026-10-12 검증 환경: macOS arm64, Go 1.26.1, Node.js 24.14.1, Bun 1.3.11, 저장소 TypeScript 6.0.2. 속도 비교나 벤치마크 결과는 아니다.
