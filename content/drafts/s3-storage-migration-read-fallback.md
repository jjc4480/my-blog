---
title: "S3 저장소를 바꾸면서 기존 파일 주소 유지하기"
date: "2026-10-12"
description: "신규 저장 경로와 기존 파일 읽기를 분리하고 fallback 오류 분류, 썸네일, CDN 캐시와 삭제 정책을 설계한다."
tags: ["s3", "storage", "migration", "cdn"]
category: "backend"
published: false
---

저장소 전환에서 새 파일 업로드가 성공하는 것은 절반만 확인한 것이다. 기존 게시물의 이미지, 다운로드 링크, 썸네일이 그대로 열려야 한다. 과거 URL이 DB와 외부 페이지에 퍼져 있다면 일괄 치환만으로 끝내기도 어렵다.

신규 쓰기 대상과 읽기 호환 경로를 분리한다. 예제의 공개 주소는 `files.example.com`, 기존 주소는 `legacy-files.example.com`으로 둔다.

## URL보다 파일 식별자를 저장한다

새 데이터에는 파일 ID, storage backend, object key, version 또는 digest, content type을 저장한다. 공개 URL은 이 메타데이터에서 만든다.

```json
{
  "fileId": "sample-file-1",
  "backend": "s3-new",
  "objectKey": "demo/objects/sample-file-1/original",
  "contentType": "image/jpeg",
  "deleted": false
}
```

기존 데이터가 URL만 가지고 있다면 알려진 도메인과 경로 규칙으로 legacy key를 추출하는 호환 계층을 둔다. 임의 URL을 서버가 그대로 가져오는 방식은 저장소 전환보다 넓은 동작이 되므로 허용된 주소 형식만 처리한다.

## fallback은 오류 종류를 구분한다

새 저장소에 없으면 기존 저장소를 조회하는 방식은 점진적인 복사와 잘 맞는다. 하지만 모든 오류에서 fallback하면 권한 문제나 장애를 파일 없음으로 숨길 수 있다.

```text
새 저장소 조회
  성공 → 반환
  명확한 NotFound → legacy 조회
  Forbidden / timeout / 서버 오류 → 오류 정책 적용
```

S3는 없는 객체 조회에서도 `ListBucket` 권한 유무에 따라 404 대신 403을 반환할 수 있다. 따라서 HTTP 코드 하나를 단순히 “없음”으로 해석하지 않는다. [S3 GetObject 문서](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html)

가능하면 파일 메타데이터의 backend로 바로 읽고, 이관 상태가 불명확한 기존 파일에만 fallback을 적용한다. 모든 읽기에서 두 저장소를 탐색하면 지연과 요청 수가 늘어난다.

## 삭제한 파일이 다시 보이지 않게 한다

새 저장소에서 파일을 지운 뒤 legacy fallback이 살아 있으면 삭제된 파일이 다시 열릴 수 있다. 삭제 tombstone을 읽기보다 먼저 확인하거나, 모든 복사본의 삭제 완료 상태를 관리한다.

권한 검사도 fallback 전후에 일관돼야 한다. 새 저장소에서는 비공개인데 기존 URL로는 공개되는 경우를 테스트한다. 서명 URL의 만료와 CDN에 남은 캐시도 삭제 즉시성의 범위에 포함한다.

## 썸네일도 별도 객체다

원본만 복사하면 과거 썸네일 주소가 깨질 수 있다. 원본과 파생 파일의 관계, 변환 옵션, 생성 버전을 함께 관리한다.

```text
file ID
  ├─ original
  ├─ thumbnail / transform-v1 / width-320
  └─ preview / transform-v2 / width-1280
```

기존 파생 파일을 복사할지 새 저장소에서 재생성할지 결정한다. 재생성하면 화질이나 방향 처리, 포맷이 달라질 수 있으므로 바이트 동등성과 시각적 동등성을 구분한다. 원본이 없고 파생 파일만 남은 경우도 별도로 다룬다.

## CDN과 경로 호환성

같은 공개 경로 뒤의 origin만 바꾸더라도 CDN에는 과거 객체나 404가 남아 있을 수 있다. 캐시 키, query parameter, content type, cache-control, content-disposition을 확인한다.

비공개 파일을 공개 CDN 키로 캐시하지 않도록 인증과 캐시 정책을 맞춘다. 파일이 바뀌는 경로라면 무효화가 필요하고, 불변 version 경로라면 새 URL로 바꾸는 정책을 사용할 수 있다.

다운로드와 영상 재생에서는 Range 요청, HEAD 요청, ETag와 조건부 요청도 확인한다. 단순 이미지 표시 성공만으로 전체 호환성이 확인되지는 않는다.

## 전환 검증 계획

실제 객체 복사나 CDN 전환은 수행하지 않았다. 공개용 검증은 합성 파일과 다음 조합으로 구성한다.

| 상태 | 기대 결과 |
|---|---|
| 신규 저장소에만 존재 | 신규 객체 반환 |
| legacy에만 존재 | 호환 경로로 조회 |
| 양쪽에 없거나 삭제됨 | 정의한 NotFound, 삭제 파일 부활 없음 |
| 신규 저장소 권한 오류 | 무조건 legacy로 우회하지 않음 |
| 원본 복사 완료·썸네일 미복사 | 정해진 fallback 또는 재생성 |
| CDN에 이전 404 캐시 | 무효화 또는 TTL 이후 정상 복구 |

복사가 끝난 뒤 fallback 호출량과 실패율을 보고 제거 시점을 정한다. 호출량이 0이라는 사실만으로 오래된 외부 링크가 더 이상 없다고 단정할 수는 없으므로 호환 기간과 접근 로그의 관찰 범위를 함께 기록한다.
