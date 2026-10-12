---
title: "규칙 기반 전처리와 ONNX 추론 API의 경계 정하기"
date: "2026-10-12"
description: "입력 정규화, 규칙 판단, 모델 실행과 결과 해석을 분리하고 합성 검증과 품질 평가를 구분한다."
tags: ["onnx", "inference", "api", "validation"]
category: "backend"
published: false
---

추론 API의 응답이 기대와 다를 때 모델만 의심하기 쉽다. 실제로는 입력 순서가 바뀌거나 정규화 방식이 학습 때와 다르거나, 규칙 단계에서 이미 다른 분기로 빠졌을 수 있다.

입력 검증, 정규화, 규칙 판단, tensor 구성, 모델 실행, 결과 해석을 분리한다. 각 단계의 버전과 관찰값을 알 수 있어야 같은 요청을 재현할 수 있다.

## 입력 계약부터 고정한다

```json
{
  "schemaVersion": "1",
  "features": {
    "length": 12.0,
    "ratio": 0.25,
    "count": 3
  }
}
```

합성 입력의 이름과 값은 예제다. 실제 모델에서는 필드별 단위, 허용 범위, 누락값, NaN과 infinity 처리, 숫자 타입을 정의한다. 서버의 map 순회 순서로 tensor를 만들면 feature 순서가 바뀔 수 있으므로 명시적인 목록을 사용한다.

문자열 정규화도 결과를 바꿀 수 있다. 공백 제거, 대소문자 변환, Unicode 정규화를 어디까지 적용할지 정하고 학습·평가·서빙에서 같은 규칙을 사용한다.

## 규칙이 맡을 일과 모델이 맡을 일

잘못된 입력은 모델에 넣기 전에 거절한다. 그다음 명확한 업무 규칙으로 결론을 낼 수 있는 범위와 모델 판단이 필요한 범위를 나눈다.

```text
입력 형식 오류 → INVALID_INPUT
업무 규칙으로 확정 → RULE_RESULT
규칙으로 확정할 수 없음 → MODEL_RESULT
모델 실행 실패 → INFERENCE_ERROR
```

모델 오류를 특정 분류의 정상 결과로 반환하면 장애가 품질 지표에 섞인다. fallback 규칙을 사용한다면 결과에 그 경로를 표현하고 적용 범위를 좁게 정한다.

규칙에 걸린 입력은 모델을 실행하지 않을 수 있으므로 “전체 요청 정확도”와 “모델이 판단한 요청의 정확도”는 분모가 다르다. 평가에서 두 값을 구분해야 한다.

## 모델 세션과 tensor 변환

ONNX Runtime의 `InferenceSession`으로 모델을 로드하고 이름별 입력을 전달한다. 실행 provider와 입력·출력 정보도 세션에서 확인할 수 있다. [ONNX Runtime Python API](https://onnxruntime.ai/docs/api/python/api_summary.html)

```text
고정된 모델 파일 로드
  → 예상 input name, dtype, shape 확인
  → feature 순서대로 배열 구성
  → 학습과 동일한 정규화
  → 모델 실행
  → output name과 shape 검증
  → label과 threshold로 업무 결과 변환
```

float32와 float64, `[features]`와 `[batch, features]`는 같은 입력이 아니다. 동적 차원 모델도 API에서는 허용 batch 크기를 제한한다. 모델이 출력하는 값이 logits인지 확률인지 확인하지 않고 threshold를 적용하지 않는다.

세션은 요청마다 새로 만들기보다 수명과 동시성을 관리해 재사용할 수 있다. 실제 병렬 호출, provider, 사용자 버퍼 공유 방식은 사용하는 버전과 실행 환경에서 검증한다.

## 모델 교체는 전처리와 함께 한다

모델 파일만 바뀌어도 feature 순서나 label mapping이 달라질 수 있다. 모델 digest, 전처리 버전, 규칙 버전, label 목록, threshold를 배포 단위로 묶는다.

```json
{
  "source": "model",
  "label": "sample-positive",
  "modelVersion": "sample-v2",
  "preprocessVersion": "sample-preprocess-v1",
  "rulesVersion": "sample-rules-v1"
}
```

예제 응답에서 버전은 재현을 위한 정보다. 실제 모델에 따라 score를 제공할 수 있지만 보정되지 않은 점수를 확률처럼 표시하지 않는다. 원본 입력 로그를 무제한 남기기보다 필요한 진단값과 허용된 추적 ID를 저장한다.

## 합성 테스트와 품질 평가

합성 데이터는 API 계약과 분기 검증에 적합하다. 그것만으로 실제 업무 데이터의 정확도를 주장할 수는 없다.

| 검증층 | 확인할 항목 |
|---|---|
| 입력 | 누락, 타입, 경계값, 과도한 크기 |
| 전처리 | feature 순서, 정규화, dtype, shape |
| 규칙 | 규칙 경계와 우선순위 |
| 실행 | 모델 누락, 이름 불일치, timeout, provider 오류 |
| 결과 | label mapping, threshold, 출력 shape |
| 품질 | 별도 평가 집합의 오류율과 데이터 구간별 차이 |

규칙과 모델을 함께 평가할 때는 규칙이 처리한 비율, 모델로 넘어간 비율, 각 경로의 오탐·미탐을 따로 본다. threshold 조정에 사용한 자료를 최종 평가에 그대로 재사용하면 과대평가할 수 있다.

## 아직 측정하지 않은 범위

이 글에서는 특정 모델 파일이나 평가 데이터셋을 실행하지 않았으므로 정확도와 지연 수치를 제시하지 않는다. 공개용 실험에서는 합성 모델로 API 계약을 먼저 확인하고, 품질은 공개 가능한 별도 평가 집합으로 측정한다.

성능 기록에는 runtime·provider·CPU 또는 GPU·스레드 수·batch 크기·입력 shape·모델 digest를 포함한다. 전처리 시간과 모델 실행 시간, 전체 API 시간을 분리하고 warm-up 여부도 고정한다. 그래야 모델 개선과 서버 경로 개선을 구분할 수 있다.
