# tsma

[![Version](https://img.shields.io/badge/version-v0.7.0-blue.svg)](https://github.com/park-jun-woo/tsma/releases)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![skills.sh](https://skills.sh/b/park-jun-woo/tsma)](https://skills.sh/park-jun-woo/tsma)

[reins](https://github.com/park-jun-woo/reins)의 결정적 퀘스트 게이트로 기존 코드의 회귀를 막습니다. 함수를 색인해 누락된 테스트를 찾고 분기 커버리지를 측정합니다. LLM 에이전트가 함수별로 테스트를 작성하며 무인 반복 실행도 지원합니다.

## 주요 기능

1. **테스트 누락 탐지** 모든 함수를 언어별 관례에 따라 테스트 파일과 연결하고 미검증 함수를 표시합니다.
2. **빠진 분기 피드백** 피드백 없이 LLM이 작성하면 커버리지가 60~70%에 그치던 사례에서 “41, 44, 70행 미실행”처럼 위치를 주자 한 번에 100%에 도달했습니다.
3. **무인 반복** `tsma scan .` 후 `tsma loop`로 생성, 검증, 재시도를 자동화합니다. 직접 제어할 때는 `tsma next`와 `tsma submit`을 씁니다.

실제 프로젝트의 함수 527개 중 246개가 100%(PASS)에 도달했고 281개는 시도한 범위에서 완료(DONE)했습니다. 남은 함수(TODO)는 없습니다.

## 빠른 시작

```bash
npx skills add park-jun-woo/tsma
```

## 설치

```bash
go install github.com/park-jun-woo/tsma/cmd/tsma@latest
```

## 동작 방식

### 무인 실행(권장)

```bash
tsma scan .           # index all functions, seed TODO items
tsma loop             # LLM generates tests, gate verifies, retries on FAIL
```

TODO 함수를 하나씩 선택하고 LLM(기본 `claude:sonnet`)으로 테스트를 생성·실행합니다. 분기 커버리지 100%이면 PASS를 확정합니다. FAIL이면 누락된 행을 알려 주고 함수당 최대 3회 시도합니다.

### 에이전트로 직접 실행

```bash
tsma scan .                            # index all functions (once)
tsma next                              # shows next TODO + authoring prompt
# write the test file to disk
tsma submit --key <FunctionName> --in <test_file>
# PASS (100%) → locked, or FAIL (with uncovered line feedback)
tsma next                              # next function
```

`tsma status`에 모두 완료로 표시될 때까지 `next`, 작성, `submit`을 반복합니다.

## 명령

| 명령 | 용도 |
|---|---|
| `tsma scan [dir]` | 프로젝트 함수 색인과 TODO 등록(기본 `.`) |
| `tsma next` | 다음 TODO 함수와 작성 프롬프트 표시 |
| `tsma submit --key <key> --in <file>` | 테스트 제출과 게이트 판정 |
| `tsma status` | 진행 현황 집계(TODO/PASS/REVIEW/DONE) |
| `tsma export` | 최종 결과를 JSONL로 출력 |
| `tsma rules` | 게이트 위반 규칙 목록 표시 |
| `tsma loop [--model backend:model] [--max-items N]` | 생성, 검증, 재시도 자동 반복 |

## 상태

| 상태 | 의미 |
|---|---|
| **TODO** | 미검증 상태로 테스트 필요 |
| **PASS** | 분기 커버리지 100%로 게이트가 확정(되돌릴 수 없음) |
| **REVIEW** | 커버리지 100%이지만 unsafe, reflect 등 우회 수단 사용으로 검토 필요 |
| **DONE** | 3회 시도 후 PASS에 이르지 못해 현재 결과로 자동 완료 |

## 실행 예시

프로젝트를 스캔해 TODO를 등록합니다.

```
$ tsma scan .
Detected: go
Indexed 527 functions
```

다음 TODO 함수를 확인합니다.

```
$ tsma next
Login  TODO
  Source: internal/api/auth/handler.go:86-119
```

테스트를 작성하고 제출한 결과입니다.

```
$ tsma submit --key Login --in internal/api/auth/handler_test.go
PASS  Login  (100% branch coverage)
```

커버리지가 100% 미만이면 실행하지 않은 행을 판정과 함께 반환합니다.

```
$ tsma submit --key ListContracts --in internal/api/contract/handler_test.go
FAIL  branch-coverage-below-100
  where: handler.go:41, handler.go:44, handler.go:70
  expected: 100% branch coverage
  actual: 65.0% (3 uncovered branch(es))
```

에이전트는 해당 행을 실행하도록 테스트를 수정해 다시 제출합니다.

## 원칙

1. **관례에 따른 연결** Go는 같은 폴더의 `handler.go` → `handler_test.go`, TS는 `.test.ts` 또는 `.spec.ts`, Python은 `test_` 접두사, Rust는 파일 내 `#[cfg(test)] mod tests` 또는 `tests/*.rs`, Java는 `src/main/java/…/Foo.java` → `src/test/java/…/FooTest.java`, C#은 `Foo.cs` → `FooTests.cs` 또는 `FooTest.cs`(`*.Tests/` 프로젝트 포함)를 사용합니다.
2. **결정적 게이트와 래칫** 기계만 PASS를 확정하며 이후에는 되돌리지 않습니다. 제출마다 디스크에 있는 테스트를 다시 실행하고 측정합니다.
3. **생성 코드 제외** `*_gen.go`, `*.pb.go`는 색인하지 않습니다.
4. **사용자 지정 제외** 루트에 `.gitignore` 문법의 `.tsmignore`를 둡니다.
5. **커버리지 측정** 목표는 100%입니다. 의존성 주입 부재와 외부 의존성으로 도달할 수 없는 분기는 3회 시도 후 DONE으로 처리합니다.
6. **우회 탐지** unsafe, reflect, linkname, `as any` 등으로 커버리지 100%를 달성하면 REVIEW로 표시합니다.

## 게이트 구조

[TANGEUL](https://github.com/park-jun-woo/reins) 문서 `internal/tsmagate/gate.md`에 규칙 15개의 반박 관계와 대상, 단일 배제 관계(테스트 실패가 커버리지 검사에 우선)를 선언합니다. 개별 규칙은 Go 함수를 이름으로 연결하고 테스트 실행과 분기 측정(`Prepare`)도 Go에서 수행합니다.

`tsma rules`로 ID·심각도·설명을 확인하고 `gate.md`에서 연결과 우선순위를 대조합니다. 코드 없이도 실패와 검토 조건, 우선순위를 읽을 수 있습니다. reins의 역할에 맞춰 초기 등록과 실행, 작성 프롬프트는 Go에 유지하고 판정 단계, 등급, 우선순위를 문서로 옮겼습니다.

## 일부 함수가 100%에 도달하지 못하는 이유

의존성을 받는 방식에 따라 테스트 가능한 분기가 달라집니다.

**인터페이스로 모의 객체를 주입하면 100%에 도달할 수 있습니다.**

```go
type Handler struct {
    svc AuthSvc              // interface — can be replaced with a mock
}
```

테스트에 원하는 값을 반환하는 모의 객체를 주입합니다.

```go
svc := mocks.NewMockAuthSvc(ctrl)
svc.EXPECT().Login(...).Return(result, nil)   // success path
svc.EXPECT().Login(...).Return(nil, err)      // error path
```

모든 입출력을 제어할 수 있어 모든 분기에 도달할 수 있습니다.

**구체 타입으로 고정하면 100%에 미치지 못할 수 있습니다.**

```go
type Handler struct {
    svc *service.SMSImportService    // struct pointer — cannot be replaced
}
```

실제 구현이 DB와 외부 API를 호출하면 특정 오류나 결과를 강제로 돌려주기 어렵습니다. 이런 결과에 의존하는 분기는 단위 테스트에서 실행하기 어렵습니다.

**처리 방식** 누락 분기를 알려 주며 3회 시도한 후 달성한 커버리지로 DONE 처리합니다. 인터페이스와 의존성 주입으로 테스트 범위를 넓히려면 대상 코드 수정이 필요합니다.

## .tsmignore

프로젝트 루트에 `.gitignore` 문법의 `.tsmignore`를 두고 색인에서 제외할 파일과 디렉터리를 적습니다.

```
# Directories (trailing slash)
vendor/
internal/generated/

# File patterns
*.gen.go
*.pb.go

# Specific paths
cmd/legacy/main.go
```

| 패턴 | 일치 대상 |
|---|---|
| `vendor/` | 모든 깊이의 `vendor` 디렉터리 |
| `*.gen.go` | `.gen.go`로 끝나는 파일 |
| `internal/db/` | 지정한 `internal/db` 디렉터리 |
| `cmd/main.go` | 해당 경로의 파일 |

`.tsmignore`가 없으면 기본 제외 목록(`vendor/`, `.git/`, `.tsma/`, `node_modules/`)만 적용합니다.

## 지원 언어

| 언어 | 감지 기준 | 색인 방식 | 테스트 실행기 | 커버리지 | 도구 |
|---|---|---|---|---|---|
| Go | `go.mod` | `go/ast` | `go test` | `go test -coverprofile` | Go |
| TypeScript | `package.json` | regex | `npx vitest` / `npx jest` | `c8` / `istanbul` | Node.js |
| Python | `pyproject.toml` / `requirements.txt` / `setup.py` | regex | `pytest` | `coverage.py` | Python + pytest |
| Rust | `Cargo.toml` | regex | `cargo test` | `cargo llvm-cov` (llvm-cov) | cargo + `cargo-llvm-cov` (`llvm-tools-preview`) |
| Java | `pom.xml` / `build.gradle` / `build.gradle.kts` | 정규식 | 가장 가까운 하위 모듈에서 `mvn -Dtest=…` / `gradle test --tests` | 하위 모듈의 JaCoCo(`jacoco.xml`) 보고서 | JDK, Maven 또는 Gradle, JaCoCo 플러그인 |
| C# | `*.csproj` / `*.sln` / `Directory.Build.props` | regex | `dotnet test --filter` | Cobertura via coverlet | .NET SDK + coverlet (`coverlet.collector`) |

## LLM 에이전트 사용법

**무인 실행** `tsma scan .` 후 `tsma loop`로 생성, 검증, 재시도, 진행 관리를 자동화합니다.

**직접 실행** `tsma scan .` 후 `tsma status`가 완료될 때까지 `tsma next`, 테스트 작성, `tsma submit --key <key> --in <file>`을 반복합니다.

## reins 도입 전 보고서

- [REPORT.md](REPORT.md) tsma 자체 테스트(함수 115개, PASS 87, DONE 28, 커버리지 95%)
- [REPORT.juicer.md](REPORT.juicer.md) juicer 테스트(함수 140개, PASS 114, DONE 26, 커버리지 96%)
- [REPORT.gozhip.md](REPORT.gozhip.md) gozhip 프로젝트(함수 527개)

## 주의 사항

분기 커버리지 100%여도 정확성을 보장하지 않습니다. tsma는 모든 분기가 실행되는지 검증합니다. 검증문이 실제로 의미 있는 내용을 검사하는지는 별도로 확인해야 합니다.

## 관련 프로젝트

[Diffblue Cover](https://www.diffblue.com/)는 강화 학습과 기호 실행으로 Java 단위 테스트를 생성하고 검증과 피드백을 반복합니다. tsma도 결정적 검증으로 반복 생성을 이끌며, LLM을 생성기로 사용합니다. Go, TypeScript, Python, Rust, Java, C#을 지원하는 오픈소스입니다.
