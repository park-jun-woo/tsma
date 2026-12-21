## tangdown:주제

- 이 문서는 `quest` 의 `Gate` 이다

## tangdown:참조

- `domain` 는 `consumer/pkg/domain` 에서 참조한다
- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `valid submission` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `testsMustPass` 는 {id: "tests-must-pass", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `branchCoverageBelow100` 은 {id: "branch-coverage-below-100", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `unsafeInTest` 는 {id: "TS-REFL-001", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `reflectDynamicInTest` 는 {id: "TS-REFL-002", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `linknameInTest` 는 {id: "TS-REFL-003", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `tsAsAnyInTest` 는 {id: "TS-REFL-TS-001", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `tsReflectInTest` 는 {id: "TS-REFL-TS-002", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `tsOwnPropertyInTest` 는 {id: "TS-REFL-TS-003", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `javaReflectInTest` 는 {id: "TS-REFL-JV-001", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `javaSetAccessibleInTest` 는 {id: "TS-REFL-JV-002", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `csReflectInTest` 는 {id: "TS-REFL-CS-001", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `csReflectInfoInTest` 는 {id: "TS-REFL-CS-002", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `rsUnsafeInTest` 는 {id: "TS-REFL-RS-001", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `rsTransmuteInTest` 는 {id: "TS-REFL-RS-002", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다
- `rsPtrInTest` 는 {id: "TS-REFL-RS-003", gate: 맥락["gate"]} 을 기준으로 하는 `domain`.`Violated` 쓰는 규칙이다

## tangdown:사안

- `제출 통과` 의 경우에
  1. `valid submission` 는 일반 규칙이다
  2. `testsMustPass` 는 실패를 보고하는 반박 규칙이다
  3. `branchCoverageBelow100` 은 실패를 보고하는 반박 규칙이다
  4. `unsafeInTest` 는 검토를 보고하는 반박 규칙이다
  5. `reflectDynamicInTest` 는 검토를 보고하는 반박 규칙이다
  6. `linknameInTest` 는 검토를 보고하는 반박 규칙이다
  7. `tsAsAnyInTest` 는 검토를 보고하는 반박 규칙이다
  8. `tsReflectInTest` 는 검토를 보고하는 반박 규칙이다
  9. `tsOwnPropertyInTest` 는 검토를 보고하는 반박 규칙이다
  10. `javaReflectInTest` 는 검토를 보고하는 반박 규칙이다
  11. `javaSetAccessibleInTest` 는 검토를 보고하는 반박 규칙이다
  12. `csReflectInTest` 는 검토를 보고하는 반박 규칙이다
  13. `csReflectInfoInTest` 는 검토를 보고하는 반박 규칙이다
  14. `rsUnsafeInTest` 는 검토를 보고하는 반박 규칙이다
  15. `rsTransmuteInTest` 는 검토를 보고하는 반박 규칙이다
  16. `rsPtrInTest` 는 검토를 보고하는 반박 규칙이다
  17. `testsMustPass` 면 `valid submission` 무효다
  18. `branchCoverageBelow100` 이면 `valid submission` 무효다
  19. `unsafeInTest` 면 `valid submission` 무효다
  20. `reflectDynamicInTest` 면 `valid submission` 무효다
  21. `linknameInTest` 면 `valid submission` 무효다
  22. `tsAsAnyInTest` 면 `valid submission` 무효다
  23. `tsReflectInTest` 면 `valid submission` 무효다
  24. `tsOwnPropertyInTest` 면 `valid submission` 무효다
  25. `javaReflectInTest` 면 `valid submission` 무효다
  26. `javaSetAccessibleInTest` 면 `valid submission` 무효다
  27. `csReflectInTest` 면 `valid submission` 무효다
  28. `csReflectInfoInTest` 면 `valid submission` 무효다
  29. `rsUnsafeInTest` 면 `valid submission` 무효다
  30. `rsTransmuteInTest` 면 `valid submission` 무효다
  31. `rsPtrInTest` 면 `valid submission` 무효다
  32. `testsMustPass` 면 `branchCoverageBelow100` 배제한다
