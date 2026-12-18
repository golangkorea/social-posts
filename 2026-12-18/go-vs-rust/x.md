# X (Twitter) 포스팅 원고 (`@GolangKorea`)

- **이미지 제한**: 1개 포스트당 최대 4장
- **단문 추천 4장**: `images/01_cover.png`, `highlights/01_excerpt_benchmarks_dark.png`, `highlights/03_code_escape_card.png`, `images/06_when_to_pick.png`

---

## 옵션 A: 단문 1건 + 카드 4장 (추천)

PlanetScale이 공개한 「Go vs Rust: What happens under the hood」 핵심 정리입니다.

- Go: LLVM 없는 자체 컴파일러로 빠른 빌드(1분 4초), 런타임 내장(GC·2 KB 고루틴) → API·CLI·분산 시스템(Vitess, Neki)
- Rust: Borrow Checker + LLVM(3분 1초), 런타임 없는 베어 바이너리 → 엄격한 p99·C 임베딩(TIN, Lead)

결국 비용을 런타임(Go)에 낼지, 컴파일 타임(Rust)에 낼지의 선택입니다.
https://planetscale.com/blog/go-vs-rust

#Golang #Go언어 #Rust #GDGGolangKorea

---

## 옵션 B: 4연속 타래 (카드 7장 전체 분할 첨부)

### [1/4] 첨부: `images/01_cover.png`, `images/02_why_compiled.png`, `highlights/01_excerpt_benchmarks_dark.png`
PlanetScale이 Go와 Rust의 내부 동작 차이를 정리했습니다.
Anthropic(CPU -70%, 메모리 -80%+)과 Laravel Cloud(PHP 97 → Go 1,294 → Rust 1,774 req/s) 사례가 보여주듯, 네이티브 컴파일과 정적 타입이 만드는 기본 성능 격차가 큽니다.

### [2/4] 첨부: `images/03_compiler_binary.png`, `images/04_memory.png`, `highlights/03_code_escape_card.png`
빌드 시간이 Go 1분 4초 vs Rust 3분 1초로 갈리는 이유는 LLVM 최적화와 런타임 구조 때문입니다.
Go는 자체 컴파일러 + 이스케이프 분석·동시 GC(기본 힙 2배, 2분 주기)로 속도를 택하고, Rust는 소유권·Borrow Checker로 GC 없는 예측 가능한 메모리를 만듭니다.

### [3/4] 첨부: `images/05_concurrency.png`, `images/06_when_to_pick.png`, `highlights/02_excerpt_tradeoffs_dark.png`
Go는 go 키워드만으로 2 KB 고루틴을 띄우고 go test -race로 레이스를 잡습니다. Rust는 대규모 동시성에 Tokio를 쓰며 컴파일 에러(E0499)로 데이터 레이스를 막습니다.
PlanetScale도 분산 DB(Vitess·Neki)는 Go, Postgres 확장(TIN·Lead)은 Rust로 나누어 사용합니다.

### [4/4] 첨부: `images/07_outro.png`
정리하면:
- Go: 빠른 개발·빌드, 간편한 동시성 + 약간의 RAM 여유
- Rust: 높은 컴파일 비용 + 극한의 p99·메모리 예측성

원문 보기: https://planetscale.com/blog/go-vs-rust
#Golang #Go언어 #Rust #GDGGolangKorea
