# Facebook & LinkedIn 포스팅 원고

- **대상 채널**:
  - Facebook 페이지: `facebook.com/gdggo`
  - LinkedIn 공식 페이지: `linkedin.com/company/gdg-golang-korea/`
  - LinkedIn 커뮤니티 그룹: `linkedin.com/groups/14515625/`
- **첨부 이미지**: `images/01_cover.png` ~ `images/07_outro.png` (전체 7장)

---

## 복붙용 본문

Go 언어 명세(golang-spec) 한국어판 Go 1.27 전면 리뉴얼 안내

공식 「The Go Programming Language Specification (go.dev/ref/spec)」 한국어판 저장소(golangkorea/golang-spec)가 Go 1.27 기준으로 전면 리뉴얼되었습니다. 과거 Go 1.9 시점에 머물러 있던 번역을 최신 표준 명세까지 모두 업데이트하고, 한·영 원문을 나란히 대조해 볼 수 있는 정적 웹 뷰어도 새롭게 구축했습니다.

1. Go 1.27 공식 명세 19개 장 · 127개 전체 섹션 100% 완역
go1.27(May 26, 2026) 기준 19개 장, 127개 섹션 전체를 한국어(ko/)로 완역하고 전수 재교정을 완료했습니다. 공식 영문 원문(en/) 역시 동일한 구조와 앵커로 100% 동기화되어 있습니다.

2. Go 1.9에서 Go 1.27까지의 언어 변화 전수 반영
- Go 1.13-1.17: 2진(0b)·8진(0o) 정수 리터럴, 16진 부동 소수점, 숫자 밑줄 구분자(_), 부호 있는 시프트 횟수, 슬라이스→배열 포인터 변환, unsafe.Add/Slice
- Go 1.18-1.20: 제네릭(타입 매개변수, 일반 인터페이스, ~T 근사 요소, 합집합 요소, 타입 집합, 인스턴스화, 타입 추론), any/comparable, unsafe.SliceData/String/StringData
- Go 1.21-1.24: 내장 함수 min/max/clear, 확장된 타입 추론, for 반복별 변수 스코프, 정수 range, 이터레이터 함수 range, 제네릭 타입 별칭
- Go 1.27: 메서드 선언의 타입 매개변수(제네릭 메서드), 모든 함수 할당 문맥에서의 타입 추론, 구조체 합성 리터럴의 중첩 필드 선택자 키

3. 외부 의존성 0개 순수 Go 웹 뷰어 & 자동 무결성 검증
외부 라이브러리 없이 Go 표준 라이브러리만으로 작성된 정적 사이트 생성기(internal/specweb)가 GitHub Pages(golangkorea.github.io/golang-spec/)에 자동 배포됩니다.
- 한국어 ↔ EN 원클릭 언어 대조 전환
- ⌘K 검색 및 다크·라이트 테마
- EBNF 문법 블록 및 원문 앵커 100% 유지
- ko/GLOSSARY.md 표준 용어집 통일과 verify_spec.py + go test -race 자동 검증

Go의 타입 시스템, 메모리 모델 주변 규칙, 제네릭과 이터레이터 명세를 정확하게 확인하고 싶을 때 한국어 공식 레퍼런스로 활용해 보시기 바랍니다. 오탈자 제보나 용어 개선 PR도 언제든 환영합니다.

Go 1.27 언어 명세에서 가장 먼저 확인해 보고 싶은 스펙은 무엇인가요?

웹 뷰어 바로가기: https://golangkorea.github.io/golang-spec/
GitHub 저장소: https://github.com/golangkorea/golang-spec

#Golang #Go언어 #Go127 #GolangSpec #GDGGolangKorea #컴파일러 #언어명세 #백엔드개발자 #개발자커뮤니티
