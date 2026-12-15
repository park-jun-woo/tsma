## tango:Subject

- this document is `Gate` of `quest`

## tango:See

- see `domain` from `consumer/pkg/domain`
- see `expression` from `tangostd/expression`

## tango:Rules

- `valid submission` uses `expression`.`IsTrue` with {value: true}
- `testsMustPass` uses `domain`.`Violated` with {id: "tests-must-pass", gate: ctx["gate"]}
- `branchCoverageBelow100` uses `domain`.`Violated` with {id: "branch-coverage-below-100", gate: ctx["gate"]}
- `unsafeInTest` uses `domain`.`Violated` with {id: "TS-REFL-001", gate: ctx["gate"]}
- `reflectDynamicInTest` uses `domain`.`Violated` with {id: "TS-REFL-002", gate: ctx["gate"]}
- `linknameInTest` uses `domain`.`Violated` with {id: "TS-REFL-003", gate: ctx["gate"]}
- `tsAsAnyInTest` uses `domain`.`Violated` with {id: "TS-REFL-TS-001", gate: ctx["gate"]}
- `tsReflectInTest` uses `domain`.`Violated` with {id: "TS-REFL-TS-002", gate: ctx["gate"]}
- `tsOwnPropertyInTest` uses `domain`.`Violated` with {id: "TS-REFL-TS-003", gate: ctx["gate"]}
- `javaReflectInTest` uses `domain`.`Violated` with {id: "TS-REFL-JV-001", gate: ctx["gate"]}
- `javaSetAccessibleInTest` uses `domain`.`Violated` with {id: "TS-REFL-JV-002", gate: ctx["gate"]}
- `csReflectInTest` uses `domain`.`Violated` with {id: "TS-REFL-CS-001", gate: ctx["gate"]}
- `csReflectInfoInTest` uses `domain`.`Violated` with {id: "TS-REFL-CS-002", gate: ctx["gate"]}
- `rsUnsafeInTest` uses `domain`.`Violated` with {id: "TS-REFL-RS-001", gate: ctx["gate"]}
- `rsTransmuteInTest` uses `domain`.`Violated` with {id: "TS-REFL-RS-002", gate: ctx["gate"]}
- `rsPtrInTest` uses `domain`.`Violated` with {id: "TS-REFL-RS-003", gate: ctx["gate"]}

## tango:Cases

- in case of `제출 통과`
  1. `valid submission` is a general rule
  2. `testsMustPass` is a counter rule, level fail
  3. `branchCoverageBelow100` is a counter rule, level fail
  4. `unsafeInTest` is a counter rule, level review
  5. `reflectDynamicInTest` is a counter rule, level review
  6. `linknameInTest` is a counter rule, level review
  7. `tsAsAnyInTest` is a counter rule, level review
  8. `tsReflectInTest` is a counter rule, level review
  9. `tsOwnPropertyInTest` is a counter rule, level review
  10. `javaReflectInTest` is a counter rule, level review
  11. `javaSetAccessibleInTest` is a counter rule, level review
  12. `csReflectInTest` is a counter rule, level review
  13. `csReflectInfoInTest` is a counter rule, level review
  14. `rsUnsafeInTest` is a counter rule, level review
  15. `rsTransmuteInTest` is a counter rule, level review
  16. `rsPtrInTest` is a counter rule, level review
  17. don't `valid submission` when `testsMustPass`
  18. don't `valid submission` when `branchCoverageBelow100`
  19. don't `valid submission` when `unsafeInTest`
  20. don't `valid submission` when `reflectDynamicInTest`
  21. don't `valid submission` when `linknameInTest`
  22. don't `valid submission` when `tsAsAnyInTest`
  23. don't `valid submission` when `tsReflectInTest`
  24. don't `valid submission` when `tsOwnPropertyInTest`
  25. don't `valid submission` when `javaReflectInTest`
  26. don't `valid submission` when `javaSetAccessibleInTest`
  27. don't `valid submission` when `csReflectInTest`
  28. don't `valid submission` when `csReflectInfoInTest`
  29. don't `valid submission` when `rsUnsafeInTest`
  30. don't `valid submission` when `rsTransmuteInTest`
  31. don't `valid submission` when `rsPtrInTest`
  32. `testsMustPass` supersedes `branchCoverageBelow100`
