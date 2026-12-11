---
title: "레거시 PHP 서비스를 MySQL에서 PostgreSQL로 옮기며 고친 쿼리들"
date: "2026-12-11"
published: true
category: "database"
tags: ["postgresql", "mysql", "php", "migration", "legacy"]
description: "SQL을 직접 작성하는 오래된 PHP 서비스를 PostgreSQL로 옮기면서 깨진 쿼리 유형과 고친 방법, 데이터 이관과 운영 전환 때 확인한 항목을 정리한다."
slug: "legacy-php-mysql-to-postgresql"
---

## 배경

오래된 PHP 웹 서비스를 MySQL에서 PostgreSQL로 옮겼다. 코드 대부분은 ORM 없이 SQL을 직접 작성하고, 비슷한 쿼리가 파일마다 반복된다.

이런 코드에서 DB를 바꾸면 문법 오류보다 "MySQL이 알아서 넘어가 주던 부분"이 더 많이 깨진다. MySQL은 느슨한 SQL 모드에서 타입이 맞지 않는 값을 조용히 변환하고, 애매한 쿼리도 결과를 하나 골라서 돌려준다. PostgreSQL은 같은 쿼리를 오류로 막는다.

한 번에 바꿀 수 없어서 전환 기간에는 같은 코드가 두 DB에서 모두 돌아가게 만들었다. 드라이버를 확인하는 함수 하나를 두고, DB마다 다른 SQL 조각을 돌려주는 헬퍼를 늘려 가는 방식이다.

```text
function sql_is_pgsql(): bool
{
    return DB::connection()->getDriverName() === 'pgsql';
}
```

아래는 실제로 자주 나온 유형 순서대로 정리한 것이다.

## 1. GROUP BY에 없는 컬럼을 SELECT하는 쿼리

가장 많이 나온 유형이다. 주문 한 건이 상품 줄 여러 개로 저장되어 있고, 목록 화면은 주문 단위로 한 줄씩 보여 준다. 기존 코드는 이렇게 되어 있었다.

```sql
SELECT * FROM order_items
WHERE user_id = 10
GROUP BY order_no
ORDER BY id DESC;
```

MySQL은 `ONLY_FULL_GROUP_BY`가 꺼져 있으면 그룹마다 행 하나를 골라 나머지 컬럼을 채운다. PostgreSQL은 집계하지 않은 컬럼이 GROUP BY에 없으면 오류를 낸다.

`GROUP BY`에 컬럼을 다 넣거나 `MAX()`로 감싸는 방법도 있지만, 그러면 한 행의 값이 아니라 컬럼마다 다른 행의 값이 섞일 수 있다. 기존 화면이 기대하는 것은 "그룹의 대표 행 하나"였으므로 윈도 함수로 대표 행을 명시적으로 고르게 바꿨다.

```sql
SELECT * FROM (
    SELECT *,
           ROW_NUMBER() OVER (PARTITION BY order_no ORDER BY id ASC) AS group_row
    FROM order_items
    WHERE user_id = 10
) grouped
WHERE group_row = 1
ORDER BY id DESC;
```

어떤 행을 대표로 고를지는 MySQL이 실제로 고르던 행과 맞췄다. 데이터가 같은 상태에서 두 DB의 결과를 비교해 보니 MySQL은 그룹에서 PK가 가장 작은 행을 돌려주고 있었고, 그래서 `ORDER BY id ASC`로 정했다. 이 동작은 MySQL이 보장하는 것이 아니므로, 바꾸기 전에 실제 데이터로 확인해야 한다.

호출하는 곳이 많아서 이 SQL을 만드는 헬퍼를 하나 두고, MySQL에서는 원래 쿼리를, PostgreSQL에서는 윈도 함수 쿼리를 만들게 했다. 그룹 개수를 같이 쓰던 쿼리는 `COUNT(*) OVER (PARTITION BY ...)`로 옮겼다.

윈도 함수는 대상 행을 정렬해야 하므로 성능 확인이 필요하다. 대부분은 WHERE 조건이 인덱스로 범위를 먼저 줄여서 문제가 없었지만, 관리자 집계 화면처럼 조건이 넓은 쿼리는 따로 `EXPLAIN ANALYZE`로 확인할 목록에 올렸다.

GROUP BY와 관련해 하나 더 있었다. 집계 결과를 쓰면서 쿼리에 없는 별칭을 읽는 코드가 있었다.

```text
$row = sql_fetch("SELECT SUM(amount) AS total, pay_method FROM orders WHERE order_no = ?", [$no]);
$checksum = $row['amount']; // 별칭은 total
```

MySQL에서는 `pay_method`가 GROUP BY 없이도 통과했고, 존재하지 않는 키를 읽는 버그는 값이 비어도 눈에 띄지 않았다. PostgreSQL에서 쿼리가 막히면서 두 문제가 같이 드러났다. 이관 작업 중에는 이런 식으로 원래 있던 버그가 같이 나오는 경우가 꽤 있다.

## 2. 대소문자 구분 검색

MySQL의 기본 collation은 대소문자를 구분하지 않아서 `LIKE '%abc%'`가 `ABC`도 찾는다. PostgreSQL의 `LIKE`는 대소문자를 구분한다. 관리자 화면에서 코드값을 소문자로 검색하면 결과가 0건이 되는 문제가 여러 화면에서 나왔다.

`ILIKE`를 쓰면 PostgreSQL에서는 해결되지만 MySQL에는 없는 문법이다. 전환 기간에는 양쪽에서 같은 결과가 나와야 해서 `LOWER()`로 맞췄다.

```sql
WHERE LOWER(p.code::text) LIKE LOWER('%ab-001%')
```

검색 대상이 숫자 컬럼인 경우도 있었다. MySQL은 숫자 컬럼에 `LIKE`를 써도 문자열로 바꿔 비교하지만, PostgreSQL은 `integer ~~ unknown` 같은 연산자 오류를 낸다. 그래서 PostgreSQL에서만 `::text`를 붙이는 헬퍼를 거쳐 검색하게 했다.

```text
function sql_text_expr(string $expr): string
{
    return sql_is_pgsql() ? "({$expr})::text" : $expr;
}
```

`LOWER()`를 붙이면 일반 B-tree 인덱스를 쓰지 못한다. 앞쪽에 `%`가 붙은 부분 검색은 원래도 인덱스를 못 쓰던 쿼리라 차이가 없었지만, 정확히 일치하는 검색이라면 `LOWER(code)` 표현식 인덱스를 고려해야 한다.

## 3. 빈 문자열과 숫자 컬럼

레거시 코드는 정수 컬럼에도 값을 문자열로 넘긴다.

```text
sql_query("UPDATE products SET shipping_fee = ? WHERE id = ?", [$fee, $id]);
```

`$fee`가 `'100'`이면 양쪽 다 문제가 없다. 폼에서 빈 값이 넘어와 `''`가 되면 MySQL 느슨한 모드는 0으로 바꿔 저장하고, PostgreSQL은 `invalid input syntax for type integer: ""` 오류를 낸다.

같은 문제가 조회에서도 나왔다. 신규 등록 화면은 ID가 비어 있는 상태로 저장 로직을 타는데, 코드가 먼저 그 ID로 기존 행을 찾았다.

```text
// 신규면 $id 가 '' 이다
$item = Item::findOrNew($id);
```

MySQL에서는 `WHERE id = ''`가 0과 비교되어 결과가 없고 새 객체를 만든다. PostgreSQL에서는 이 조회 자체가 오류다. 비어 있으면 조회하지 않도록 고쳤다.

```text
$item = empty($id) ? new Item() : Item::findOrNew($id);
```

입력값이 정수 자리에 들어가는 곳은 값을 넣기 전에 정규화하는 함수를 거치게 했다. 빈 값은 0이나 NULL 중 컬럼에 맞는 값으로 바꾸고, `'12abc'`처럼 앞부분만 숫자인 값은 MySQL이 하던 대로 앞의 숫자만 쓴다. MySQL과 결과가 달라지면 화면 동작이 바뀌므로, 고치는 기준은 "PostgreSQL에서도 MySQL과 같은 값이 저장되는가"로 잡았다.

## 4. 정수 곱셈 오버플로

장바구니 금액은 `SUM(price * qty)`로 계산한다. 두 컬럼이 `integer`이면 PostgreSQL은 곱셈 결과도 `integer`로 계산하고, 범위를 넘으면 `integer out of range` 오류를 낸다. MySQL은 정수 연산을 64비트로 처리해서 같은 값이 문제없이 계산된다.

실제 주문에서 범위를 넘는 경우는 드물지만, 수량 입력을 크게 넣는 것만으로 오류를 낼 수 있었다. 곱하기 전에 `BIGINT`로 올리는 헬퍼로 바꿨다.

```text
function sql_sum_product(string $a, string $b): string
{
    if (sql_is_pgsql()) {
        return "SUM(CAST({$a} AS BIGINT) * CAST({$b} AS BIGINT))";
    }
    return "SUM(({$a}) * ({$b}))";
}
```

테스트는 수량을 아주 크게 넣은 경계값으로 두 DB에서 같은 합계가 나오는지 확인한다.

## 5. 0000-00-00 날짜

MySQL에는 `0000-00-00 00:00:00` 같은 zero date가 저장될 수 있고, 레거시 코드는 이 값을 "아직 없음"으로 써 왔다. 날짜 컬럼에 `0`을 넣어 날짜를 비우는 코드도 있었다. PostgreSQL에는 zero date가 없어서 이 값들은 저장되지 않는다.

이관할 때는 날짜 컬럼이 NULL을 허용하면 NULL로, 허용하지 않으면 `1970-01-01`을 "값 없음" 표시로 바꿨다. 애플리케이션 쪽은 "날짜가 비었는가"를 판단하는 코드가 파일마다 제각각이었다. `substr($date, 0, 1) != '0'`처럼 첫 글자를 보는 곳도 있었다. 이를 함수 하나로 모았다.

```text
function is_zero_date($date): bool
{
    return in_array($date, [
        null, '', 0, '0',
        '0000-00-00', '0000-00-00 00:00:00',
        '1970-01-01', '1970-01-01 00:00:00',
    ], true);
}
```

저장하는 쪽도 날짜를 비울 때 `0` 대신 DB에 맞는 값을 돌려주는 함수를 거치게 했다. 이관한 데이터와 새로 쓰는 데이터가 같은 표현을 쓰도록 맞추는 것이 목적이다.

## 6. 문자열 키를 따옴표 없이 비교하기

주문번호는 문자열 컬럼인데, 일부 코드가 따옴표 없이 비교하고 있었다.

```sql
SELECT ... FROM orders WHERE order_no = 2026010112345
```

MySQL은 문자열 컬럼을 숫자로 바꿔 비교하므로 결과가 나온다. PostgreSQL은 `character varying = bigint` 연산자가 없다는 오류를 낸다. 비교 값을 문자열로 넘기도록 고쳤다.

## 데이터 이관과 운영 전환

쿼리 호환 작업과 별개로, 데이터를 옮기는 절차도 문서로 정리하고 리허설을 반복했다. 확인한 항목 위주로 적는다.

**원본 무결성 먼저 확인.** 오래 운영한 MySQL에는 MyISAM처럼 손상에 약한 엔진의 테이블이 남아 있을 수 있다. 원본이 손상된 채로 옮기면 PostgreSQL 쪽에서 PK 중복으로 실패하거나, 행이 조용히 빠질 수 있다. 이관 전에 `mysqlcheck --check --extended`로 원본을 검사하고, 오류가 있으면 원본부터 복구하는 단계를 절차에 넣었다.

**PostgreSQL이 표현할 수 없는 값을 미리 센다.** 이관 전에 읽기 전용으로 전체 테이블을 검사했다.
- `BIGINT UNSIGNED` 컬럼 값이 PostgreSQL `BIGINT` 범위를 넘는지
- zero date와 잘못된 날짜가 몇 건인지
- binary 컬럼에 들어 있는 값이 실제로는 문자열인지

마지막 항목은 실제로 걸렸다. binary 타입으로 선언됐지만 `%` 같은 문자열을 담고 있는 컬럼이 있었다. 그대로 옮기면 `bytea`가 되어 애플리케이션이 읽을 수 없다. 이런 컬럼은 `varchar`로 바꿔 옮겼다.

**쓰기를 완전히 멈춘 뒤 옮긴다.** 외부 요청과 배치 작업을 모두 멈추고, 원본 DB에 쓰는 연결이 남아 있지 않은지 확인한 뒤 덤프를 시작했다.

**검증은 세 단계로 했다.**
1. 테이블별 행 수 비교
2. 원본 PK 전체를 대상으로 누락 검사
3. 무작위 표본 행 비교와 컬럼별 통계(합계, 최솟값, 최댓값 등) 비교

행 수가 같아도 값이 다를 수 있어서 3단계까지 통과해야 애플리케이션을 띄우기로 정했다.

**데이터를 넣은 뒤 할 일.** `COPY`로 데이터를 넣고 나면 시퀀스가 1부터 다시 시작하므로, 각 테이블의 최댓값으로 시퀀스를 맞춘다. 보조 인덱스는 데이터 적재 뒤에 만든다. 마지막으로 `ANALYZE`를 실행해 플래너 통계를 채운다. 이것을 빠뜨리면 첫 요청부터 실행 계획이 나쁘게 잡힐 수 있다.

## 회고

- 깨진 쿼리 대부분은 MySQL이 느슨하게 넘어가 주던 부분이었다. 고칠 때 기준을 "PostgreSQL 문법에 맞게"가 아니라 "MySQL에서 나오던 결과와 같게"로 잡아야 화면 동작이 바뀌지 않는다.
- 전환 기간에 두 DB를 모두 지원하려면 DB마다 SQL 조각을 돌려주는 헬퍼를 두는 방식이 관리하기 쉬웠다. 헬퍼마다 두 DB에서 같은 결과가 나오는지 확인하는 테스트를 같이 둔다.
- 경계값 테스트(아주 큰 수량, 빈 ID, zero date)가 실제 오류를 가장 많이 잡았다.
- 데이터 이관은 원본 검사, 표현 범위 검사, 쓰기 중지, 3단계 검증, 시퀀스·인덱스·통계 순서로 진행했고, 각 단계의 통과 조건을 문서에 미리 적어 두었다. 리허설 때 같은 문서로 반복할 수 있었다.
