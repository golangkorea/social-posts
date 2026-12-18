# Instagram 포스팅 원고 (`@golang.korea`)

- **첨부 이미지 (캐러셀 7장, `4:5` · `1080×1350`)**: `images/01_cover.png` ~ `images/07_outro.png`
- **업로드 팁**: 인스타 업로드 화면 좌측 하단 비율 확장 버튼(`<>`)을 눌러 `1:1` 대신 `4:5` 원본 비율로 선택해 올려주세요 (좌우 `34px` 안전 여백이 있어 `3:4` 프로필 그리드에서도 글자가 잘리지 않습니다).
- **웹 뷰어 / 원문 링크**: https://golangkorea.github.io/golang-spec/ / https://github.com/golangkorea/golang-spec (프로필 링크 `golangkorea.github.io/social` 안내)

---

## 복붙용 피드 본문

Go 언어의 공식 규칙을 가장 정확하게 정의한 문서, 「Go 프로그래밍 언어 명세 (The Go Programming Language Specification)」 한국어판이 Go 1.27 기준으로 전면 리뉴얼되었습니다.

Go 1.9 시기에 멈춰 있던 번역을 최신 Go 1.27까지 끌어올리고, 한·영 대조가 가능한 전용 정적 웹 뷰어까지 새롭게 오픈한 내용을 7장 카드뉴스로 정리했습니다.

1. Go 1.27 공식 명세 19개 장 · 127개 섹션 100% 완역
공식 go.dev/ref/spec (Go 1.27) 전 섹션을 한국어로 번역하고 전수 재교정했으며, 영문 원문(en/)도 100% 동기화했습니다.

2. Go 1.9 → Go 1.27 언어 진화 전수 반영
- Go 1.13-1.17: 0b/0o 리터럴, 숫자 구분자 _, unsafe.Add/Slice
- Go 1.18-1.20: 제네릭(타입 매개변수, ~T 근사 요소, 타입 집합, 타입 추론), any/comparable
- Go 1.21-1.24: min/max/clear, for 반복별 스코프, 정수·이터레이터 range, 제네릭 타입 별칭
- Go 1.27: 메서드 선언의 타입 매개변수(제네릭 메서드), 함수 할당 문맥 타입 추론, 중첩 필드 선택자 키

3. 외부 의존성 0개, 순수 Go 한·영 대조 웹 뷰어
표준 라이브러리만으로 만든 정적 생성기(internal/specweb)가 golangkorea.github.io/golang-spec/에 자동 배포됩니다. 한·영 원클릭 전환, ⌘K 검색, EBNF 문법 및 원문 앵커 보존을 지원합니다.

4. 표준 용어 통일과 자동 무결성 검증
ko/GLOSSARY.md 용어 기준을 정립하고, verify_spec.py와 go test -race로 모든 내부 링크·앵커·EBNF 블록을 자동 검사합니다.

Go 1.27 언어 명세에서 가장 먼저 확인해 보고 싶은 스펙이나 문법 규칙은 무엇인가요? 댓글로 공유해 주세요.

웹 뷰어와 GitHub 저장소는 프로필 링크(golangkorea.github.io/social)에서도 바로 방문하실 수 있습니다.

#Golang #Go언어 #Go127 #GolangSpec #GDGGolangKorea #언어명세 #컴파일러 #백엔드개발자

---

## Instagram 스토리 티저 문구 (링크 스티커용)

- 상단 문구: `Go 언어 명세 한국어판 Go 1.27 전면 리뉴얼`
- 하단 문구: `19개 장 127개 섹션 100% 완역 & 한·영 대조 웹 뷰어 오픈`
- 링크 스티커 URL: `https://golangkorea.github.io/golang-spec/`
