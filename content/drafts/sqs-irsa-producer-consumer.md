---
title: "SQS 발행·소비 권한을 IRSA로 분리하기"
date: "2026-10-12"
description: "ServiceAccount와 IAM 역할을 연결하고 SQS 발행자·소비자 및 환경별 접근 범위를 나눈다."
tags: ["aws", "sqs", "iam", "kubernetes", "gitops"]
category: "infra"
published: false
---

메시지 처리 코드가 있어도 실행 중인 Pod에 큐 접근 권한이 없으면 발행이나 수신 단계에서 실패한다. 개발 환경에서는 동작하지만 운영 환경에서만 실패한다면 실행 주체와 대상 리소스를 함께 확인해야 한다.

## 구현한 범위

개발·운영 환경의 ServiceAccount와 IAM Role을 연결하는 IRSA 설정을 분리했다. 결제 이벤트의 SQS 발행·소비에 필요한 동작과 대상 큐를 정책에 명시했다. S3·SES 연동용 역할 설정에도 기여했지만, 이 글에서는 SQS 접근 경로만 다룬다.

## 신뢰 관계와 큐 권한을 나눈다

IRSA에서는 Kubernetes ServiceAccount의 토큰을 이용해 IAM 역할의 임시 자격 증명을 얻는다. 역할의 신뢰 정책은 누가 역할을 사용할 수 있는지, 권한 정책은 그 역할이 무엇을 할 수 있는지 정한다. OIDC provider와 ServiceAccount annotation 외에도 해당 기능을 지원하는 SDK의 자격 증명 경로가 필요하다. 구성 기준은 [EKS ServiceAccount 역할 연결 문서](https://docs.aws.amazon.com/eks/latest/userguide/associate-service-account-role.html)다.

가상 서비스의 연결은 다음처럼 구분한다.

```text
sample-dev / payment-publisher ServiceAccount
  → 개발 발행 역할 → 개발 큐
sample-prod / payment-publisher ServiceAccount
  → 운영 발행 역할 → 운영 큐
sample-prod / payment-consumer ServiceAccount
  → 운영 소비 역할 → 운영 큐
```

신뢰 정책에서는 대상 클러스터의 OIDC provider, `aud`, namespace와 ServiceAccount 이름이 포함된 `sub`를 확인한다. annotation에 역할 ARN을 넣는 것만으로 신뢰 관계가 만들어지는 것은 아니다.

## 실제 호출에서 필요한 동작을 정한다

| 실행 주체 | 기본적으로 검토할 SQS 동작 |
|---|---|
| 발행자 | `sqs:SendMessage` |
| 소비자 | `sqs:ReceiveMessage`, `sqs:DeleteMessage` |
| 처리 중 visibility를 연장하는 소비자 | `sqs:ChangeMessageVisibility` |
| 큐 이름 조회나 속성 조회를 하는 코드 | `sqs:GetQueueUrl`, `sqs:GetQueueAttributes` |

정책의 Resource는 해당 환경의 큐 ARN으로 제한한다. batch API도 대응하는 IAM 동작을 확인한다. 정확한 매핑은 [SQS API 권한 표](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-api-permissions-reference.html)를 따른다. 교차 계정 큐나 고객 관리 KMS 키를 쓰는 경우에는 큐·키 정책 등 추가 조건도 검토해야 한다.

## 권한 오류를 확인하는 순서

Pod가 사용하는 ServiceAccount, 역할 신뢰 정책, 실제 사용 중인 자격 증명, 호출 동작과 대상 큐를 순서대로 확인한다. 로그에는 자격 증명이나 토큰 원문을 남기지 않는다. 정책을 넓히기 전에 실패한 API와 리소스를 구분한다.

발행자와 소비자의 역할을 분리하면 검토할 정책 수는 늘어난다. 대신 발행 프로세스가 메시지를 읽거나 삭제할 이유가 없는 경우 그 권한을 제외할 수 있다. 역할 분리는 이벤트 중복이나 누락을 해결하지 않는다. Outbox와 소비 멱등성은 별도로 필요하다.

## 검증할 접근 경로

이 글의 가상 역할과 큐로 AWS 접근 테스트를 실행하지는 않았다. 다음은 공개 예제의 검증 계획이다.

- 발행 역할은 지정한 큐에 전송할 수 있고 수신·삭제는 거절된다.
- 소비 역할은 수신·삭제할 수 있고 불필요한 전송은 거절된다.
- 개발 역할로 운영 큐에 접근하면 거절된다.
- 다른 namespace의 같은 이름 ServiceAccount는 역할을 사용할 수 없다.
- 애플리케이션이 사용하는 자격 증명이 의도한 역할에 해당한다.

매니페스트 변경만으로 이러한 접근 결과나 클러스터 격리 수준까지 검증했다고 볼 수는 없다.
