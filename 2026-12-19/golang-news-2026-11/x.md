# X (Twitter) 포스팅 원고 (`@GolangKorea`)

- **이미지 제한**: 1개 포스트당 최대 4장
- **단문 추천 4장**: `images/01_cover.png`, `highlights/02_excerpt_jsonv2_dark.png`, `highlights/03_code_jsonv2_migration_card.png`, `highlights/05_code_go128_literals_card.png`

---

## 옵션 A: 단문 1건 + 카드/하이라이트 4장 (추천)

Golang News 2026년 11월호 핵심 정리입니다.

- Go 17주년: Green Tea GC 기본화, json/v2 GA(언마샬링 최대 10배), 제네릭 Set/Map 승인
- Go 1.28 동결: SIMD 기본 활성화 & return {}, err 타입 생략 리터럴
- 오픈소스: go-yaml v4, Yaegi v2(1,044/1,066), Ekuma(goja 대비 8배), tabc
- 실무 글: 16KB 확률적 자료구조, Resend Node.js→Go 전환, PGO 내부

웹 아카이브: https://golangkorea.github.io/social-posts/news/2026-11/
원문: https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md

#Golang #Go언어 #GolangNews #GDGGolangKorea

---

## 옵션 B: 7연속 타래 (`images/` 7장 + `highlights/` 6장 + 링크 단독 분리)

### [1/7] 첨부: `images/01_cover.png`, `images/02_go_official.png`, `highlights/01_excerpt_17years_dark.png`
Golang News 2026년 11월호 16편을 요약 카드 + 원문/코드 하이라이트로 모았습니다.
Go 17주년을 맞아 Go 1.26(new(42), Green Tea GC), Go 1.27(제네릭 메서드, json/v2 GA), Go 1.28(SIMD·타입 생략 리터럴)과 2027년 로드맵이 공개되었습니다.

### [2/7] 첨부: `highlights/02_excerpt_jsonv2_dark.png`, `highlights/03_code_jsonv2_migration_card.png`
encoding/json/v2(Go 1.27 GA)는 잘못된 UTF-8·중복 키 거부 기본값과 함께 언마샬링 성능이 최대 10배 빨라졌습니다.
v1이 내부적으로 v2 옵션으로 구현돼 있어 AllowDuplicateNames 같은 옵션으로 단계적 전환이 가능합니다.

### [3/7] 첨부: `highlights/05_code_go128_literals_card.png`
Go 1.26의 new(expr)와 Go 1.28의 타입 생략 복합 리터럴(return {}, err)을 Before/After 코드로 비교했습니다.
11년 넘게 논의된 개선으로 보일러플레이트를 크게 줄여줍니다.

### [4/7] 첨부: `images/03_new_projects_1.png`, `images/04_new_projects_2.png`, `highlights/04_excerpt_oss_releases_dark.png`
11월 오픈소스 릴리스: go-yaml v4.0.0(yaml.v3 공식 후속), Yaegi v2(표준 테스트 641→1,044/1,066), 순수 Go JS 엔진 Ekuma(test262 99.99%, goja 대비 8배), GoLand 2026.3(VS Code·Cursor 프리뷰), 브라우저 OCI 런타임 tabc.

### [5/7] 첨부: `images/05_tutorials.png`, `images/06_deep_dives.png`, `highlights/06_excerpt_deepdives_dark.png`, `images/07_outro.png`
Alex Edwards 2026 Go 툴링 총정리, //go:embed 컴파일러·링커 추적, 100만 문자열을 16KB로 집계하는 확률적 자료구조, Resend Node.js→Go 전환기, GUI 5종 비교, PGO 내부 원리까지.

#Golang #Go언어 #GolangNews #GDGGolangKorea

### [6/7] 첨부: 없음 (웹 아카이브 링크 단독)
웹 아카이브에서 요약 카드와 코드 하이라이트를 한눈에 보실 수 있습니다.
https://golangkorea.github.io/social-posts/news/2026-11/

### [7/7] 첨부: 없음 (GitHub 원문 링크 단독)
GitHub에서 Golang News 2026년 11월호 전체 원문과 링크를 확인하실 수 있습니다.
https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md
