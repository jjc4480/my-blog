---
title: "스킬 마켓플레이스의 설치 계약과 Go CLI 구조"
date: "2026-10-12"
description: "manifest 검증부터 안전한 설치 교체, 갱신과 제거, CLI와 TUI의 공통 서비스 계층까지 설계한다."
tags: ["go", "cli", "tui", "skills", "packaging"]
category: "workflow"
published: false
---

스킬 설치기는 설치 실패 시 기존 버전을 보존하고, 갱신 시 권한 변경을 표시해야 한다. 제거 시에는 설치한 파일과 사용자가 만든 파일을 구분한다.

마켓플레이스를 만든다면 먼저 패키지 계약과 설치 상태를 정의한다. 아래 manifest는 설명을 위한 독자적인 예제이며 특정 에이전트 제품의 플러그인 형식은 아니다.

## 패키지와 설치 기록

```json
{
  "schemaVersion": 1,
  "name": "sample-contract-review",
  "version": "1.2.0",
  "entry": "skills/contract-review/SKILL.md",
  "requires": {"installer": ">=1.0.0"},
  "capabilities": ["repository-read"],
  "files": ["skills/contract-review/SKILL.md"]
}
```

패키지에는 manifest와 파일 목록, 배포 아카이브의 digest를 둔다. 설치 기록에는 실제 설치한 버전·digest·파일·설치 위치를 별도로 저장한다. 원격 목록의 최신 버전이 바뀌어도 현재 설치 상태를 다시 계산할 수 있어야 한다.

버전 표기는 [Semantic Versioning](https://semver.org/)을 적용할 수 있지만, 무엇을 공개 계약으로 볼지 정하지 않으면 숫자만 맞춘 셈이 된다. 명령 이름, 입력 형식, 권한 요구, 생성 결과 중 어떤 변경이 호환성을 깨는지 패키지 정책으로 정의한다.

## 설치는 검증과 적용을 분리한다

```text
manifest 읽기 및 호환성 확인
  → 아카이브 다운로드
  → digest와 신뢰 정책 확인
  → 임시 디렉터리에 압축 해제
  → 경로와 파일 목록 검증
  → 설치 계획 표시
  → 버전 디렉터리 반영
  → 활성 버전 포인터 교체
```

digest는 다운로드한 바이트의 무결성을 확인한다. 신뢰할 수 없는 서버가 아카이브와 digest를 함께 바꾸면 게시자 신원을 증명하지 못한다. 서명이나 신뢰된 배포 메타데이터는 별도 문제다.

압축 파일의 절대 경로, 상위 디렉터리 이동, 심볼릭 링크를 통한 설치 경로 탈출을 검사한다. 파일 수와 압축 해제 크기도 제한한다. 설치 중 임의 스크립트를 자동 실행하는 구조는 스킬 문서 복사보다 훨씬 넓은 권한을 요구한다.

## 갱신과 제거가 실패해도 복구할 수 있어야 한다

같은 파일을 덮어쓰다 종료되면 구버전과 신버전이 섞인다. 버전별 디렉터리를 만들고 검증된 버전을 활성화하는 식으로 쓰기 범위를 줄일 수 있다. 파일 교체와 설치 DB 저장 사이에도 장애가 날 수 있으므로 작업 journal을 남겨 다음 실행에서 복구한다.

갱신 시에는 버전뿐 아니라 capability의 차이를 보여 준다. manifest에 권한을 적었다고 실행이 격리되는 것은 아니다. 실행기가 그 권한을 실제로 제한하거나, 제한하지 못하는 범위를 드러내야 한다.

제거는 설치 기록에 있는 파일만 대상으로 한다. 사용자가 내용을 수정했다면 원래 digest와 비교해 보존 또는 명시적인 처리 대상으로 분류한다. 패키지 부모 디렉터리를 통째로 지우는 방식은 피한다.

## CLI와 TUI에서 같은 로직 쓰기

```go
type InstallPlan struct {
    Package string
    Version string
    Digest  string
    AddedCapabilities []string
}

type Installer interface {
    Plan(ctx context.Context, name, version string) (InstallPlan, error)
    Apply(ctx context.Context, plan InstallPlan) error
}
```

`Plan`은 변경할 버전과 digest를 고정한다. `Apply`는 계획을 다시 검증하고 그 아티팩트를 적용한다. 사용자가 계획을 보는 동안 원격 최신 버전이 바뀌었다고 다른 바이트를 설치하면 안 된다.

CLI는 구조화된 JSON 출력과 종료 코드, TUI는 진행 상태와 선택 인터페이스를 담당한다. 다운로드·검증·설치 로직은 서비스 계층을 공유한다. TUI에서 취소해도 context가 네트워크 요청과 설치 단계까지 전달되도록 한다.

## 바이너리 배포와 검증

Go 바이너리는 OS와 아키텍처별로 빌드하고 각 아티팩트의 체크섬을 배포한다. 버전 문자열, 소스 revision, 빌드 도구 버전을 추적할 수 있게 한다. 설치기 자체 갱신도 사용 중인 실행 파일 교체와 중단 복구를 고려해야 한다.

설치기는 배포하지 않았으며 다음 테스트도 실행하지 않았다.

- 다운로드를 중단해도 기존 활성 버전이 동작한다.
- 경로 탈출 아카이브는 설치 디렉터리 밖에 파일을 만들지 않는다.
- 동시에 같은 패키지를 설치하면 설치 잠금으로 충돌을 처리한다.
- 활성화 직후 종료해도 journal로 완료 또는 복구 상태를 결정한다.
- CLI와 TUI의 같은 입력이 같은 설치 계획을 만든다.
