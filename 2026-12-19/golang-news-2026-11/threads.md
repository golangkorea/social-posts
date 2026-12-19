# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 8개 연속 스레드(타래), 각 글에 요약 카드(`images/`) + 원문/코드 하이라이트(`highlights/`) 페어링 첨부
- **원문 링크**: 마지막 타래 뒤에 링크별로 1개씩 단독 분리 배치 (7/8 웹 아카이브, 8/8 GitHub 원문 — 이미지 없이 링크 미리보기 카드 노출)

---

## [1/8] 훅 + Go 오픈소스 17주년 (`images/01_cover.png`, `images/02_go_official.png`, `highlights/01_excerpt_17years_dark.png`)

Golang News 2026년 11월호 핵심 소식 16편을 요약 카드와 원문·코드 하이라이트로 함께 정리했습니다.

11월 10일 Go 오픈소스 공개 17주년을 맞아 Go 팀이 지난 1년과 2027년 로드맵을 공개했습니다.
- Go 1.26: new(42) 같은 초기값 표현식 지원, Green Tea GC 기본 활성화
- Go 1.27: 제네릭 메서드, encoding/json/v2 & jsontext 정식(GA) 출시
- Go 1.28 & 2027년: 타입 생략 복합 리터럴(return {}, err), AMD64·ARM64 NEON·Wasm SIMD 정식 졸업, Go 1.29 arm64 SVE와 제네릭 Set/Map(x/exp/collection) 및 proposal 프로세스 개편

---

## [2/8] encoding/json/v2 & 마이그레이션 (`highlights/02_excerpt_jsonv2_dark.png`, `highlights/03_code_jsonv2_migration_card.png`)

6년간 준비한 encoding/json/v2와 jsontext가 Go 1.27에서 정식(GA)에 도달했습니다.

- 안전한 기본값: 유효하지 않은 UTF-8과 중복 키 거부, nil 슬라이스/맵은 [] / {}로 직렬화, 구조체 필드 대소문자 구분 매칭
- 성능 향상: 마샬링은 v1과 비슷하지만, 언마샬링은 벤치마크 기준 최대 10배 빨라졌습니다
- 점진 전환: v1이 내부적으로 v2 옵션으로 구현되어 있어 DefaultOptionsV2() + AllowDuplicateNames(true)처럼 필요한 동작만 골라 단계적으로 옮길 수 있고, MarshalJSONTo(*jsontext.Encoder)로 할당도 줄일 수 있습니다

---

## [3/8] Go 1.26 → Go 1.28 문법 변화 (`highlights/05_code_go128_literals_card.png`)

11월 24일 Go 1.28 개발 동결과 함께 11년 넘게 논의된 타입 생략 복합 리터럴이 들어옵니다.

Go 1.26의 new(expr)와 조합하면 반복적인 헬퍼 함수(ptr(30) 등)와 중복 타입명(ConfigResponse{}) 없이도 return {}, err처럼 간결하고 타입 안전한 코드를 작성할 수 있습니다. 물론 컴파일러가 문맥상 타입을 추론할 수 있는 자리에서만 생략이 허용됩니다.

---

## [4/8] 주요 오픈소스 릴리스 (`images/03_new_projects_1.png`, `images/04_new_projects_2.png`, `highlights/04_excerpt_oss_releases_dark.png`)

11월 오픈소스 생태계 릴리스도 구체적인 숫자로 보면 더 흥미롭습니다.

- go-yaml v4.0.0: 아카이브된 gopkg.in/yaml.v3 공식 후속작. Load/Dump 옵션, 플러그인 시스템, 디버깅 CLI 추가 (v2·v3는 보안 패치만 유지)
- Yaegi v2: go/types + SSA 기반 전면 재작성으로 Go 표준 테스트 1,066개 중 1,044개 통과 (기존 641개)
- Ekuma: Ebitengine 제작자의 cgo 없는 순수 Go ES2026 JS 엔진. test262 99.99% 통과, goja 대비 약 8배 속도
- GoLand 2026.3: JetBrains Air 워크트리 에이전트 통합, VS Code·Cursor 무료 코드 인텔리전스 프리뷰 공개
- tabc: 헤드리스 Chromium Wasm 리눅스 커널 위에서 별도 VM 없이 컨테이너를 띄우는 실험적 Go OCI 런타임

---

## [5/8] 튜토리얼 & 실무 기술 회고 (`images/05_tutorials.png`, `images/06_deep_dives.png`, `highlights/06_excerpt_deepdives_dark.png`)

실무에 바로 써먹을 학습 자료와 장애·성능 분석도 풍성합니다.

- Alex Edwards의 2026년판 Go 툴링 총정리 (테스트·벤치마크·리팩터링·AI 워크플로우)
- //go:embed 컴파일러·링커 내부 동작 추적: 심볼을 직접 쓰지 않아도 import _ "embed"가 필수인 이유
- 확률적 자료구조 5종(Bloom filter·Count-min sketch·HyperLogLog·t-digest·Top-k): 100만 개 고유 문자열을 단 16KB 메모리로 집계하는 원리
- Resend의 Node.js → Go 이메일 API 전환기: 대용량 JSON 이벤트 루프 블로킹을 해소하고 병행 검증으로 CPU·메모리를 절감
- Go GUI 5종 비교(Fyne·Cogent Core·Wails·templ+htmx·Qt) & Go 컴파일러 PGO 내부 최적화(핫 콜 사이트 인라이닝·핫 루프 정렬)

---

## [6/8] 마무리 & 질문 (`images/07_outro.png`)

11월호에 실린 16편의 전체 요약과 원문 링크는 아래 이어지는 스레드에서 바로 보실 수 있습니다.

11월 소식 중 가장 기대되는 변화(json/v2, 제네릭 Set/Map, return {}, err, Ekuma 등)는 무엇인가요?

---

## [7/8] 웹 아카이브 링크 (이미지 없음 · 링크 단독)

웹 아카이브에서 요약 카드와 코드 하이라이트를 한눈에 보실 수 있습니다.
https://golangkorea.github.io/social-posts/news/2026-11/

---

## [8/8] GitHub 원문 링크 (이미지 없음 · 링크 단독)

GitHub에서 Golang News 2026년 11월호 전체 원문과 링크를 확인하실 수 있습니다.
https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md
