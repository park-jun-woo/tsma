## tangdown:주제
- 이 문서는 `tsmagate` 의 `Evidence` 이다

## tangdown:참조
- `판단` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `측정 실패` 는 {value: 맥락["failed"]} 을 기준으로 하는 `판단`.`IsTrue` 쓰는 규칙이다
- `분기 미달` 은 {value: 맥락["covered"]} 을 기준으로 하는 `판단`.`IsNotTrue` 쓰는 규칙이다
- `측정 없음` 은 {value: 맥락["reported"]} 을 기준으로 하는 `판단`.`IsNotTrue` 쓰는 규칙이다
- `실패 건수 있음` 은 {value: 맥락["failures"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-CS-001 검출` 은 {value: 맥락["counts"]["TS-REFL-CS-001"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-CS-002 검출` 은 {value: 맥락["counts"]["TS-REFL-CS-002"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-JV-001 검출` 은 {value: 맥락["counts"]["TS-REFL-JV-001"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-JV-002 검출` 은 {value: 맥락["counts"]["TS-REFL-JV-002"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-003 검출` 은 {value: 맥락["counts"]["TS-REFL-003"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-002 검출` 은 {value: 맥락["counts"]["TS-REFL-002"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-RS-003 검출` 은 {value: 맥락["counts"]["TS-REFL-RS-003"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-RS-002 검출` 은 {value: 맥락["counts"]["TS-REFL-RS-002"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-RS-001 검출` 은 {value: 맥락["counts"]["TS-REFL-RS-001"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-TS-001 검출` 은 {value: 맥락["counts"]["TS-REFL-TS-001"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-TS-003 검출` 은 {value: 맥락["counts"]["TS-REFL-TS-003"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-TS-002 검출` 은 {value: 맥락["counts"]["TS-REFL-TS-002"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다
- `TS-REFL-001 검출` 은 {value: 맥락["counts"]["TS-REFL-001"], target: 0} 을 기준으로 하는 `판단`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안
- `FailedRun` 의 경우에
  1. `측정 실패` 는 일반 규칙이다
- `CoverageGap` 의 경우에
  1. `분기 미달` 은 일반 규칙이다
  2. `측정 실패` 는 예외 규칙이다
  3. `측정 없음` 은 예외 규칙이다
  4. `측정 실패` 면 `분기 미달` 무효다
  5. `측정 없음` 이면 `분기 미달` 무효다
- `PreferFailure` 의 경우에
  1. `실패 건수 있음` 은 일반 규칙이다
- `CsReflectInTest` 의 경우에
  1. `TS-REFL-CS-001 검출` 은 일반 규칙이다
- `CsReflectInfoInTest` 의 경우에
  1. `TS-REFL-CS-002 검출` 은 일반 규칙이다
- `JavaReflectInTest` 의 경우에
  1. `TS-REFL-JV-001 검출` 은 일반 규칙이다
- `JavaSetAccessibleInTest` 의 경우에
  1. `TS-REFL-JV-002 검출` 은 일반 규칙이다
- `LinknameInTest` 의 경우에
  1. `TS-REFL-003 검출` 은 일반 규칙이다
- `ReflectDynamicInTest` 의 경우에
  1. `TS-REFL-002 검출` 은 일반 규칙이다
- `RsPtrInTest` 의 경우에
  1. `TS-REFL-RS-003 검출` 은 일반 규칙이다
- `RsTransmuteInTest` 의 경우에
  1. `TS-REFL-RS-002 검출` 은 일반 규칙이다
- `RsUnsafeInTest` 의 경우에
  1. `TS-REFL-RS-001 검출` 은 일반 규칙이다
- `TsAsAnyInTest` 의 경우에
  1. `TS-REFL-TS-001 검출` 은 일반 규칙이다
- `TsOwnPropertyInTest` 의 경우에
  1. `TS-REFL-TS-003 검출` 은 일반 규칙이다
- `TsReflectInTest` 의 경우에
  1. `TS-REFL-TS-002 검출` 은 일반 규칙이다
- `UnsafeInTest` 의 경우에
  1. `TS-REFL-001 검출` 은 일반 규칙이다
