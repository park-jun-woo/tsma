## tangdown:주제
- 이 문서는 `tsmagate` 의 `Storage` 이다

## tangdown:참조
- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `실행 성공` 은 {value: 맥락["failed"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `보고서 누락` 은 {value: 맥락["reported"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `분기 누락` 은 {value: 맥락["covered"]} 을 기준으로 하는 `비교`.`IsNotTrue` 쓰는 규칙이다
- `최종 시도` 는 {value: 맥락["attempt"], target: 맥락["limit"]} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다

## tangdown:사안
- `SaveTest` 의 경우에
  1. `실행 성공` 은 일반 규칙이다
  2. `보고서 누락` 은 예외 규칙이다
  3. `분기 누락` 은 예외 규칙이다
  4. `최종 시도` 는 예외 규칙이다
  5. `보고서 누락` 이면 `실행 성공` 무효다
  6. `분기 누락` 이면 `실행 성공` 무효다
  7. `최종 시도` 면 `분기 누락` 무효다
