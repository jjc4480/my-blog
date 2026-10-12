---
title: "Lambda 이미지와 영상 처리에서 작업 경계를 나누기"
date: "2026-10-12"
description: "EXIF 방향, 모델 준비, 디코딩 메모리, FFmpeg와 결과 이벤트의 실패 구간을 분리한다."
tags: ["lambda", "image", "video", "ffmpeg", "pipeline"]
category: "backend"
published: false
---

이미지 한 장은 작아 보여도 디코딩하면 메모리 사용량이 커진다. 영상은 파일 크기 외에 길이, 해상도, 프레임 수와 codec이 처리 시간을 좌우한다. 다운로드부터 추론과 인코딩까지 한 함수에서 무제한 병렬로 돌리면 어느 단계의 자원이 부족한지 찾기 어렵다.

입력 검증, 원본 준비, 이미지 또는 영상 처리, 결과 저장, 완료 통지를 분리한다. 예제는 합성 이미지와 짧은 테스트 영상만 사용한다.

## 작업 식별자와 입력 버전

S3 이벤트는 중복될 수 있고 순서를 보장하지 않는다. 따라서 bucket과 key만으로 “한 번 처리한 파일”을 정의하면 같은 경로에 덮어쓴 새 객체를 놓칠 수 있다. [S3 이벤트 전달 설명](https://docs.aws.amazon.com/AmazonS3/latest/userguide/notification-how-to-event-types-and-destinations.html)

```text
job identity
  source object version
  transform version
  model digest
  output options
```

버전 관리를 사용하지 않는다면 불변 object key 또는 업로드 기록과 digest로 입력을 고정한다. ETag를 모든 업로드에서 원본의 MD5라고 가정하지 않는다. 처리 작업은 동일한 입력과 변환 조합을 다시 받아도 같은 결과를 가리켜야 한다.

## 이미지 방향과 전처리 순서

이미지에는 픽셀 데이터와 별개로 EXIF 방향 정보가 들어갈 수 있다. 화면에서 보이는 방향과 모델 입력 방향이 다르면 좌표나 분류 결과가 달라진다.

일반적인 순서는 방향 정규화, 색상 모드 변환, 크기 조정, 모델 입력 정규화다. Pillow의 `exif_transpose`는 방향에 따른 변환을 적용하고 방향 태그를 정리하는 기능을 제공한다. [Pillow ImageOps 문서](https://pillow.readthedocs.io/en/stable/reference/ImageOps.html#PIL.ImageOps.exif_transpose)

저장 결과에 예전 방향 태그가 남아 이중 회전되지 않는지 확인한다. crop이나 bounding box를 반환한다면 좌표가 원본 픽셀 기준인지 정규화한 이미지 기준인지도 계약으로 남긴다.

## 메모리와 임시 저장소

8비트 RGBA 이미지 한 장의 원시 픽셀은 대략 `width × height × 4`바이트다. 여기에 원본 버퍼, 변환본, 모델 tensor와 런타임 메모리가 추가된다. 압축 파일의 바이트 수만으로 입력을 제한하면 충분하지 않다.

Lambda에서는 메모리 설정이 CPU 자원에도 영향을 준다. [메모리 설정 문서](https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html)를 기준으로 실행 시간을 함께 측정한다. `/tmp`는 별도의 임시 저장소이므로 파일 중간 산출물의 용량과 정리 정책도 필요하다. [임시 저장소 문서](https://docs.aws.amazon.com/lambda/latest/dg/configuration-ephemeral-storage.html)

동시에 여러 파일을 처리할 때는 파일별 최대 메모리와 동시성을 곱해 예산을 잡는다. FFmpeg나 모델 런타임 내부의 스레드도 외부 병렬 처리와 겹칠 수 있다.

## 모델 준비와 FFmpeg 실행

모델은 버전과 digest를 고정하고, 실행 환경에서 재사용 가능한 세션으로 준비한다. warm 환경의 재사용은 최적화이며 보장은 아니므로 cold start에서도 준비가 가능해야 한다. 초기화 실패를 빈 성공 결과로 바꾸지 않는다.

영상은 먼저 metadata를 확인해 허용 길이·해상도·stream 수를 검사한다. 다운로드한 로컬 파일을 입력으로 사용하고, subprocess 실행은 셸 문자열 연결 대신 인자 배열로 구성한다. 실행 시간과 stderr 크기도 제한한다.

[FFmpeg의 옵션](https://ffmpeg.org/ffmpeg.html)은 입력과 출력의 위치에 따라 적용 범위가 달라진다. 사용한 바이너리 빌드, codec, 옵션을 고정해야 같은 변환을 재현할 수 있다. 모든 프레임을 메모리에 모은 뒤 처리하는 구조는 피하고 필요한 프레임을 순차 처리한다.

## 완료 이벤트와 실패 이벤트

```text
입력 준비 → 처리 → 임시 결과 업로드 → 결과 검증
  → job 성공 저장 + 완료 이벤트 의도 저장
  → 이벤트 발행
```

결과 업로드 전 완료 이벤트를 보내면 소비자가 없는 파일을 읽게 된다. 업로드 후 상태 저장에 실패한 객체는 고아 결과로 회수할 수 있게 작업 ID를 남긴다.

일시 실패는 재시도 상태로 두고, 재시도 한도를 소진한 최종 실패만 실패 이벤트로 보낼 수 있다. 실패 이벤트 발행도 실패할 수 있으므로 job 상태와 발행 의도를 내구성 있게 저장한다. 출력 객체가 다시 입력 이벤트를 만들지 않도록 prefix나 bucket 경계도 분리한다.

## 공개용 검증 범위

Lambda나 FFmpeg를 실행해 측정한 결과는 아직 없다. 검증용 파일에는 EXIF 방향 조합, 투명 이미지, 큰 해상도의 작은 압축 파일, 오디오 없는 영상, 손상 파일을 포함한다.

확인할 결과는 방향과 크기, 결과 파일 읽기 가능 여부, 중복 이벤트 처리, timeout 후 재시도, `/tmp` 정리다. 시간과 메모리를 측정할 때는 Lambda 메모리·아키텍처·임시 저장소 크기, runtime·모델·FFmpeg 버전, 입력 픽셀 수와 영상 길이, cold/warm 여부를 같이 적는다.

단일 성공 샘플의 처리 시간을 전체 파이프라인 성능으로 일반화하지 않는다. 입력 검증 실패와 모델 추론 실패, 결과 저장 실패를 분리해야 어느 구간을 개선할지도 보인다.
