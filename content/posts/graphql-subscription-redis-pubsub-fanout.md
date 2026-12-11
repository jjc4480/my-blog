---
title: "GraphQL 구독을 Redis pub/sub로 여러 서버에 나눠 보낼 때 챙긴 것들"
date: "2026-12-11"
published: true
category: "backend"
tags: ["go", "graphql", "redis", "websocket", "gqlgen"]
description: "커밋 뒤에만 발행하기, 채널당 Redis 구독 하나로 묶기, 구독 정리와 재연결의 경합, 재연결을 포기했을 때 구독을 끝내는 방법을 정리한다."
slug: "graphql-subscription-redis-pubsub-fanout"
series: "여러 사람이 함께 고치는 문서"
seriesOrder: 3
---

## 배경

여러 사람이 같은 문서를 동시에 편집하는 화면을 만들었다. 한 사람이 칸을 고치면 같은 문서를 연 다른 사람 화면에도 바로 반영되어야 한다. API는 gqlgen 기반 GraphQL이라서 변경 알림은 GraphQL subscription으로 내보내고, 전송은 WebSocket을 쓴다.

서버가 한 대면 메모리 안에서 채널로 나눠 주면 끝난다. 하지만 API 서버는 여러 대로 떠 있고, 쓰기 요청을 받은 서버와 구독 연결을 들고 있는 서버가 다를 수 있다. 그래서 서버 사이 전달은 Redis pub/sub에 맡겼다.

구조 자체는 흔하다. 쓰기를 처리한 서버가 Redis 채널에 발행하고, 구독자를 가진 서버들이 그 채널을 구독해 받은 메시지를 WebSocket 연결로 내보낸다. 이 글은 구조보다 구현하고 리뷰하면서 걸린 부분을 정리한다.

## 1. 커밋된 뒤에만 발행한다

처음에는 쓰기 로직 끝에서 바로 발행하는 방식을 생각했다. 그런데 쓰기는 트랜잭션 안에서 일어나고, 발행 시점에는 아직 커밋 전이다. 이때 알림을 받은 클라이언트가 바로 다시 조회하면 바뀌기 전 값을 읽을 수 있고, 트랜잭션이 롤백되면 일어나지 않은 변경을 알린 셈이 된다.

그래서 발행은 커밋 훅에서 한다. Ent는 트랜잭션에 `OnCommit` 훅을 걸 수 있고, 다음 커미터를 먼저 실행한 뒤 성공했을 때만 발행하면 된다. 롤백되면 훅 자체가 실행되지 않는다.

```go
func publishAfterCommit(ctx context.Context, tx *ent.Tx, bus ChangeBus, change *Change) {
	tx.OnCommit(func(next ent.Committer) ent.Committer {
		return ent.CommitFunc(func(ctx context.Context, tx *ent.Tx) error {
			if err := next.Commit(ctx, tx); err != nil {
				return err // 커밋 실패: 알리지 않는다
			}
			// 요청 ctx가 이미 끝나 가도 발행은 시도한다. 대신 시간 상한을 둔다.
			pubCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer cancel()
			if err := bus.Publish(pubCtx, change); err != nil {
				slog.Warn("change publish failed", "doc_id", change.DocID, "error", err)
			}
			return nil // 발행 실패가 쓰기 결과를 바꾸지 않는다
		})
	})
}
```

여기서 정한 규칙은 두 가지다.

- 발행 실패는 쓰기 실패가 아니다. 이미 커밋된 데이터를 알림 실패 때문에 실패로 응답하면 클라이언트는 재시도하고, 같은 쓰기가 두 번 들어온다. 발행 실패는 로그만 남긴다.
- 알림은 전달을 보장하지 않는다. 대신 클라이언트가 구독을 다시 연결할 때 문서를 한 번 조회해서 상태를 맞춘다. pub/sub는 놓친 메시지를 다시 주지 않으므로, 복구 경로를 조회 쪽에 두는 편이 단순하다.

실제로 아무것도 바뀌지 않은 요청도 알리지 않는다. 같은 요청이 재전송되어 이전 결과를 그대로 돌려준 경우, 버전 충돌로 거절한 경우, 값이 이미 같아서 저장을 생략한 경우가 그렇다. 쓰기 로직이 ctx에 담긴 기록에 "이번에는 생략" 표시를 남기고, 커밋 훅은 그 표시를 보고 발행을 건너뛴다.

## 2. 채널마다 Redis 구독은 하나만 연다

문서 하나를 열 명이 보고 있으면 한 서버에 같은 문서 구독이 여러 개 생긴다. 구독마다 Redis `SUBSCRIBE`를 따로 하면 Redis 연결 수가 접속자 수만큼 늘어난다.

그래서 서버 안에서 채널마다 Redis 구독은 하나만 열고, 그 아래에 핸들러를 여러 개 붙이는 구조로 만들었다. Redis에서 메시지가 오면 그 채널의 핸들러 전부에 나눠 준다.

```go
type subscription[T any] struct {
	pubsub    *redis.PubSub
	cancel    context.CancelFunc
	handlerMu sync.RWMutex
	handlers  map[string]func(context.Context, T) error
}

type Fanout[T any] struct {
	client *redis.Client
	mu     sync.RWMutex
	subs   map[string]*subscription[T] // 채널 → Redis 구독 하나
}
```

GraphQL 리졸버에는 `<-chan T`를 돌려줘야 하므로, 핸들러 하나가 버퍼 있는 출력 채널 하나에 메시지를 넣는 형태가 된다. 출력 채널이 가득 차면 기다리지 않고 버린다. 느린 클라이언트 하나 때문에 같은 채널의 다른 핸들러 전달이 밀리면 안 되기 때문이다. 버린 메시지는 지표로 남기고, 그 클라이언트는 다음 재조회 때 상태를 맞춘다.

## 3. 구독 정리와 핸들러 추가가 겹칠 때

마지막 핸들러가 빠지면 그 채널의 Redis 구독도 닫는다. 이 부분에서 경합이 있었다.

1. A 요청이 맵에서 채널의 구독을 찾는다. `f.mu`는 풀었다.
2. 그 사이 B 요청이 마지막 핸들러를 빼고, 핸들러가 비었으니 구독을 맵에서 지우고 닫는다.
3. A가 이미 닫힌 구독에 핸들러를 붙인다.

A의 핸들러는 메시지를 영영 받지 못한다. 에러도 나지 않아서 화면만 조용히 멈춘다.

맵을 확인하는 일과 핸들러를 붙이는 일이 같은 잠금 안에 있지 않아서 생긴 문제다. 고친 방식은 핸들러를 붙이거나 뗄 때 `f.mu`를 쥔 채로 하는 것이다. 잠금 순서는 `f.mu` 다음 `handlerMu`로 정하고, 구독 정리와 재연결도 같은 순서를 따르게 했다.

```go
func (f *Fanout[T]) addHandler(channel, id string, h func(context.Context, T) error) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	sub, ok := f.subs[channel]
	if !ok {
		return false // 호출한 쪽이 새 구독을 만든다
	}
	sub.handlerMu.Lock()
	sub.handlers[id] = h
	sub.handlerMu.Unlock()
	return true
}

func (f *Fanout[T]) dropIfIdle(channel string, expected *subscription[T]) {
	f.mu.Lock()
	defer f.mu.Unlock()
	sub, ok := f.subs[channel]
	if !ok || sub != expected { // 그 사이 다른 구독으로 바뀌었으면 손대지 않는다
		return
	}
	sub.handlerMu.RLock()
	idle := len(sub.handlers) == 0
	sub.handlerMu.RUnlock()
	if idle {
		delete(f.subs, channel)
		sub.cancel()
		_ = sub.pubsub.Close()
	}
}
```

`sub != expected` 비교도 필요하다. 정리하려고 마음먹은 구독과 지금 맵에 있는 구독이 다를 수 있기 때문이다. 그 사이 재연결로 새 구독이 들어왔다면 새 구독을 지우면 안 된다.

## 4. 재연결할 때 핸들러를 언제 옮기는가

Redis 연결이 끊기면 같은 채널을 다시 구독하고 기존 핸들러를 새 구독으로 옮긴다. 처음에는 재연결을 시작할 때 핸들러 목록을 복사해 두고, 재구독이 성공하면 그 복사본으로 새 구독을 만들었다.

재연결은 백오프를 두고 여러 번 시도하므로 시간이 걸린다. 그동안 새 클라이언트가 붙거나 기존 클라이언트가 떠난다. 시작할 때 떠 둔 복사본을 쓰면 그 사이 붙은 핸들러가 빠지고, 이미 떠난 핸들러가 다시 살아난다.

그래서 핸들러는 새 구독으로 바꾸는 순간에 `f.mu`를 쥔 채 지금 구독에서 복사한다. 그 시점에 핸들러가 하나도 없으면 새 구독을 만들지 않고 정리한다.

```go
f.mu.Lock()
cur, ok := f.subs[channel]
if !ok || cur != old {
	f.mu.Unlock()
	_ = newPubSub.Close() // 이미 다른 경로가 처리했다
	return
}
old.handlerMu.RLock()
handlers := maps.Clone(old.handlers) // 교체 순간의 핸들러
old.handlerMu.RUnlock()
if len(handlers) == 0 {
	delete(f.subs, channel)
	f.mu.Unlock()
	_ = newPubSub.Close()
	return
}
f.subs[channel] = &subscription[T]{pubsub: newPubSub, cancel: cancel, handlers: handlers}
f.mu.Unlock()
```

## 5. 재연결을 포기하면 구독을 끝낸다

정해진 횟수만큼 재연결에 실패하면 처음 구현은 맵에서 구독을 지우고 끝냈다. 이러면 이미 붙어 있던 GraphQL 구독들은 출력 채널이 열린 채로 남는다. 클라이언트 입장에서는 연결이 살아 있으니 다시 구독할 이유가 없고, 메시지는 더 오지 않는다. 3번과 같은 "조용히 멈춘 구독"이 다른 경로로 생긴다.

그래서 재연결을 포기하면 그 구독에 붙은 핸들러의 출력 채널을 모두 닫게 했다. gqlgen은 리졸버가 돌려준 채널이 닫히면 해당 구독을 끝내고, 클라이언트는 구독 종료를 받아 다시 구독하고 조회해서 상태를 맞춘다. 실패를 클라이언트가 알 수 있는 형태로 바꾸는 것이다.

이렇게 하려면 핸들러 ID마다 출력 채널을 닫는 함수를 따로 보관해야 한다. 순서도 중요했다. 핸들러를 붙인 다음 닫기 함수를 등록하면, 붙은 직후 재연결이 포기되는 경우 그 핸들러의 채널은 닫히지 않는다. 닫기 함수를 먼저 등록하고 나서 핸들러를 붙인다.

```go
id := f.newHandlerID()
f.setCloser(id, safeClose) // 먼저 등록
if err := f.subscribeAs(ctx, channel, id, handler); err != nil {
	f.clearCloser(id)
	safeClose()
	return nil, err
}
```

`safeClose`는 뮤텍스와 `closed` 플래그로 한 번만 닫는다. 브로드캐스트 쪽에서 이미 복사해 간 핸들러가 닫힌 채널에 보내려 할 수 있으므로, 보내기도 같은 뮤텍스 안에서 `closed`를 확인한 뒤에 한다. 이렇게 하지 않으면 닫힌 채널에 보내다가 panic이 난다.

## 정리

- 변경 알림은 커밋 훅에서 발행하고, 발행 실패는 쓰기 결과와 분리한다. 놓친 알림은 클라이언트가 재조회로 복구한다.
- 서버 안에서는 채널당 Redis 구독 하나에 핸들러 여러 개를 붙인다. 느린 클라이언트의 메시지는 기다리지 않고 버린다.
- 맵 확인과 핸들러 추가·제거는 같은 잠금 안에서 하고, 잠금 순서를 한 가지로 정한다. 정리할 대상이 아직 그 구독인지 포인터로 비교한다.
- 재연결 시 핸들러는 교체하는 순간에 옮긴다.
- 복구할 수 없으면 출력 채널을 닫아서 클라이언트가 다시 구독하게 한다. 에러 없이 멈춘 구독을 남기지 않는다.

3, 4, 5번은 동시성 테스트를 만들면서 드러났다. Redis 재구독 함수와 재시도 횟수·대기 시간을 필드로 빼 두면 테스트에서 "재구독이 계속 실패한다", "재시도 도중 핸들러가 붙는다" 같은 상황을 바로 만들 수 있다.
