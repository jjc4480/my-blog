---
title: "조직 단위 잠금을 잡은 뒤에는 다시 읽고 판단하기"
date: "2026-12-11"
published: true
category: "backend"
tags: ["go", "postgresql", "concurrency", "entgo", "transaction"]
description: "트리 구조 데이터를 여러 경로에서 고칠 때 PostgreSQL advisory lock으로 조직 단위 잠금을 두고, 잠금 뒤에 다시 읽은 값으로만 판단하도록 바꾼 과정을 정리한다."
slug: "tenant-lock-then-reread"
series: "여러 사람이 함께 고치는 문서"
seriesOrder: 2
---

## 배경

항목마다 그 항목을 이루는 하위 항목과 개수를 적은 구성 문서가 있다. 구성 문서는 헤더 하나와 여러 줄로 이루어진다. 헤더에는 버전과 상태(`DRAFT`, `PUBLISHED`, `ARCHIVED`)가 있고, 한 항목에는 `PUBLISHED` 구성 문서가 하나만 있어야 한다. 줄은 상위 항목과 하위 항목의 쌍이다. 하위 항목도 자기 구성 문서를 가질 수 있어서 전체가 트리가 되고, 트리 어딘가에서 자기 자신을 다시 만나면(순환) 안 된다.

이 데이터는 헤더 수정, 줄 추가·수정·이동, 일괄 가져오기처럼 여러 경로에서 바뀐다. 새 버전을 `PUBLISHED`로 올리면 이전 버전은 `ARCHIVED`로 바뀐다. 각 경로가 따로 검증을 하고 있었는데, 요청이 동시에 들어오면 서로의 변경을 보지 못한 채 검증을 통과하는 경우가 생겼다.

## 행 잠금으로 부족했던 이유

같은 행을 두 요청이 동시에 고치는 문제라면 `SELECT ... FOR UPDATE`로 그 행을 잠그면 된다. 그런데 여기서 지켜야 하는 규칙은 한 행에 걸려 있지 않다.

- "한 항목에 `PUBLISHED`는 하나"는 같은 항목의 헤더 여러 개에 걸린다.
- "순환이 없다"는 트리 전체에 걸린다. A 요청은 X 아래에 Y를 넣고, B 요청은 Y 아래에 X를 넣는다. 각 요청이 검사할 때는 순환이 없지만 둘 다 커밋되면 순환이 생긴다. 두 요청이 건드리는 행은 서로 다르다.

트리는 한 조직 안에서만 이어지므로 잠금 범위를 조직 하나로 잡았다. 구성 문서를 바꾸는 모든 경로가 쓰기 전에 같은 조직 잠금을 잡는다. 같은 조직의 구성 문서 쓰기는 한 번에 하나씩 처리되고, 다른 조직끼리는 서로 기다리지 않는다.

## advisory lock으로 조직 잠금 만들기

PostgreSQL의 `pg_advisory_xact_lock`은 정수 키 하나로 잠금을 잡고, 트랜잭션이 커밋되거나 롤백되면 알아서 풀린다. 푸는 코드를 따로 두지 않아도 되는 점이 좋았다.

```go
type TreeLock struct{ postgres bool }

var ErrLockNeedsTx = errors.New("tree lock requires a transaction")

// 키는 다른 advisory lock과 겹치지 않게 접두어를 붙여 해시한다.
func treeLockKey(orgID string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("item-tree:" + orgID))
	return int64(h.Sum64())
}

func (l *TreeLock) Lock(ctx context.Context, orgID string) error {
	tx := ent.TxFromContext(ctx)
	if tx == nil {
		// 트랜잭션 밖에서 잡으면 그 문장이 끝나자마자 풀린다. 잡은 것처럼 보이지만 아무것도 막지 않는다.
		return ErrLockNeedsTx
	}
	if !l.postgres {
		return nil // SQLite 단위 테스트
	}
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", treeLockKey(orgID))
	return err
}
```

트랜잭션이 없으면 에러를 내도록 한 이유는 주석에 적은 그대로다. 트랜잭션 없이 advisory xact lock을 부르면 그 문장 하나가 트랜잭션이 되어 곧바로 풀린다. 에러가 나지 않으니 잠금이 없다는 걸 알아채기 어렵다.

## 잠금 전에 읽은 값으로 판단하면

처음 구현은 이런 순서였다.

1. 헤더를 읽는다.
2. 헤더 상태와 입력을 보고 검증한다.
3. 조직 잠금을 잡는다.
4. 쓴다.

잠금을 잡았으니 안전해 보이지만, 판단은 1번에서 읽은 값으로 했다. 3번에서 잠금을 기다리는 동안 다른 요청이 헤더를 `ARCHIVED`로 바꾸고 커밋할 수 있다. 그러면 이미 보관 상태가 된 구성 문서에 줄을 추가하게 된다. 에러도 나지 않는다.

잠금이 의미를 가지려면 판단에 쓰는 값은 모두 잠금 뒤에 읽어야 한다. 다만 잠금 키(조직)를 알려면 먼저 한 번 읽어야 한다. 그래서 "읽기 → 잠금 → 다시 읽기"가 된다.

```go
// relock은 헤더로 조직을 찾아 잠그고, 잠금 뒤의 헤더를 돌려준다.
// 호출한 쪽은 반환값으로만 판단한다.
func (s *Service) relock(ctx context.Context, id int) (*ent.Header, error) {
	h, err := s.headers.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	orgID, err := s.orgOf(ctx, h)
	if err != nil {
		return nil, err
	}
	if err := s.lock.Lock(ctx, orgID); err != nil {
		return nil, err
	}
	return s.headers.Get(ctx, id) // 기다리는 동안 바뀌었을 수 있다
}
```

헤더 수정과 삭제는 이 함수가 돌려준 값으로 상태 전환 여부를 판단하도록 바꿨다. 줄 쓰기도 검증 순서를 옮겼다. 원래는 "헤더의 항목과 줄의 항목이 같은가", "하위 항목이 같은 조직인가" 같은 검증을 먼저 하고 마지막에 잠금을 잡았는데, 이 검증을 모두 잠금 뒤로 옮겼다.

## 기다리는 동안 대상이 바뀌었으면 거부한다

다시 읽은 값이 처음과 다르면 어떻게 할지도 정해야 했다.

- 요청을 시작할 때 `PUBLISHED`였던 헤더가 잠금 뒤에 `PUBLISHED`가 아니면 거부한다. 그 사이 새 버전으로 교체됐다는 뜻이고, 사용자는 이전 버전을 보고 수정한 것이다. "구성 문서가 새 버전으로 바뀌었습니다. 다시 확인하세요"라는 충돌 에러를 돌려준다.
- 처음부터 `DRAFT`나 `ARCHIVED`였던 헤더는 원래 허용하던 대로 둔다. 바뀐 게 없기 때문이다.
- 줄을 수정할 때는 잠금 뒤에 그 줄이 아직 같은 헤더에 속해 있는지 확인한다. 다른 요청이 줄을 옮겼거나 지웠으면 같은 충돌 에러를 낸다.

```go
func (s *Service) requireLineStillIn(ctx context.Context, lineID int, before *int) error {
	after, err := s.lines.HeaderID(ctx, lineID)
	if ent.IsNotFound(err) {
		return ErrHeaderReplaced
	}
	if err != nil {
		return err
	}
	if lo.FromPtr(after) != lo.FromPtr(before) {
		return ErrHeaderReplaced
	}
	return nil
}
```

조용히 최신 상태에 맞춰 쓰는 방법도 생각했지만, 사용자가 본 화면과 다른 대상에 쓰게 되므로 거부하고 다시 확인하게 했다.

줄 이동은 두 헤더 사이에서 일어나므로 옮기기 전 헤더와 옮길 헤더를 모두 잠근다. 두 헤더가 서로 다른 조직이면 키가 두 개가 되는데, 잠금 순서가 요청마다 다르면 교착이 생긴다. 키를 중복 제거하고 정렬해서 항상 같은 순서로 잡는다.

## 생성과 이전 버전 전환을 한 트랜잭션으로

새 구성 문서를 `PUBLISHED`로 만들 때는 같은 항목의 이전 `PUBLISHED`를 `ARCHIVED`로 바꿔야 한다. 처음 코드는 생성과 전환이 각각 따로 커밋됐다. 생성 뒤 전환이 실패하면 `PUBLISHED`가 두 개 남는다. 동시에 두 요청이 새 버전을 만들면 각자 상대를 아직 못 본 상태로 생성하고 전환해서, 역시 둘이 남을 수 있었다.

한 번의 시도를 트랜잭션 하나로 묶었다. 조직 잠금 → 잠금 뒤 버전 이름 중복 재검사 → 생성 → 이전 `PUBLISHED` 전환 순서다. 전환이 실패하면 생성도 롤백된다.

여기서 걸린 점이 하나 있다. 구성 문서 코드는 서버가 무작위로 만들고, 유니크 제약에 걸리면 새 코드로 다시 시도한다. 이 재시도를 트랜잭션 안에서 하면 안 된다. PostgreSQL은 문장 하나가 실패하면 그 트랜잭션을 abort 상태로 만들고, 이후 문장은 모두 거부한다. 그래서 재시도 루프는 트랜잭션 바깥에 두고, 시도할 때마다 새 트랜잭션을 연다.

```go
created, err := createWithUniqueCode(ctx, newCode, func(code string) (*ent.Header, error) {
	var h *ent.Header
	err := s.withTx(ctx, func(ctx context.Context) error {
		if err := s.lock.Lock(ctx, orgID); err != nil {
			return err
		}
		if err := s.checkVersionUnique(ctx, in.ItemID, in.Version); err != nil {
			return err // 잠금 뒤에 다시 본다
		}
		var err error
		if h, err = s.headers.Create(ctx, in, code); err != nil {
			return err
		}
		if in.Status == StatusPublished {
			return s.headers.ArchiveOthers(ctx, h.ID)
		}
		return nil
	})
	return h, err
}, isCodeConflict)
```

## 순환 검사는 최종 조합으로, 잠금 뒤에

줄 수정 입력은 바꾸는 필드만 들어온다. 하위 항목만 바꿀 수도 있고, 상위 항목만 바꿀 수도 있고, 소속 헤더만 바꿀 수도 있다. 처음에는 하위 항목이 입력에 있을 때만 순환 검사를 했다. 그러면 상위 항목만 바꾸는 수정은 검사 없이 지나간다.

검사 대상은 입력이 아니라 저장될 결과다. 입력에 없는 필드는 현재 값으로 채워서 최종 (부모, 하위) 쌍을 만들고, 그 쌍이 지금 저장된 쌍과 다를 때만 순환 검사를 한다. 같으면 이미 저장된 관계이므로 볼 필요가 없다. 이 검사도 잠금 뒤에 한다. 앞에서 본 X·Y 예처럼 순환은 다른 요청과 합쳐져야 생기므로, 같은 조직의 쓰기가 순서대로 처리되는 상태에서 검사해야 의미가 있다.

## 동시성 테스트: 고정 대기 대신 pg_locks를 본다

동시성 테스트는 PostgreSQL 컨테이너에서 돌린다. 기본 형태는 이렇다.

1. 트랜잭션 A에서 조직 잠금을 잡고 대기한다.
2. 고루틴에서 요청 B를 시작한다. B는 잠금에서 막혀야 한다.
3. A가 상태를 바꾸고 커밋한다.
4. B가 잠금을 얻은 뒤 바뀐 상태를 보고 거부하는지 확인한다.

처음에는 2번 다음에 `time.Sleep(100 * time.Millisecond)`를 넣었다. B가 잠금 대기에 들어갔으리라는 가정이다. CI가 느리면 B가 잠금에 도착하기 전에 A가 커밋해 버리고, 테스트는 잠금 없이도 통과한다. 검증하려던 경합을 만들지 못한 채 초록불이 켜진다.

고정 대기를 없애고, `pg_locks`에서 아직 승인되지 않은 advisory lock이 생길 때까지 기다리게 바꿨다.

```go
func waitForAdvisoryWaiter(t *testing.T, db *sql.DB) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		err := db.QueryRow(
			`SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted`,
		).Scan(&n)
		require.NoError(t, err)
		if n > 0 {
			return // B가 실제로 잠금을 기다리고 있다
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("잠금을 기다리는 세션이 생기지 않았다")
}
```

이렇게 하면 "B가 잠금에서 막힌 상태에서 A가 커밋한다"는 순서가 보장된다.

단위 테스트는 SQLite로 돌리므로 잠금이 아무것도 하지 않는다. 그러면 운영 코드에서 잠금 주입을 빠뜨려도 단위 테스트로는 알 수 없다. 의존성 조립 코드를 대상으로 "각 서비스에 잠금이 주입되어 있는가"를 확인하는 테스트를 따로 두었다.

## 정리

- 규칙이 한 행이 아니라 여러 행이나 그래프 전체에 걸리면 행 잠금으로는 막을 수 없다. 규칙이 성립하는 범위(여기서는 조직)로 잠금을 잡는다.
- 잠금을 잡았으면 판단에 쓰는 값은 잠금 뒤에 다시 읽는다. 잠금 키를 정하려고 먼저 읽은 값은 키를 정하는 데만 쓴다.
- 기다리는 동안 대상이 바뀌었으면 조용히 맞춰 쓰지 말고 충돌로 돌려준다.
- 함께 바뀌어야 하는 쓰기는 한 트랜잭션에 넣는다. PostgreSQL에서는 실패한 문장 뒤 트랜잭션을 계속 쓸 수 없으므로 재시도는 트랜잭션 바깥에서 한다.
- 부분 수정의 검증은 입력이 아니라 저장될 최종 값으로 한다.
- 동시성 테스트에서 고정 시간 대기는 경합을 재현한다는 보장이 없다. 데이터베이스의 실제 대기 상태를 확인한다.
