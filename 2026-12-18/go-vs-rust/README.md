# 2026-12-18 · Go vs Rust: 내부 동작 원리로 보는 선택 기준 (Go vs Rust: What happens under the hood)

## 메타데이터

- **정리일**: 2026-12-18
- **원문 제목**: Go vs Rust: What happens under the hood
- **원문 작성**: Ahmed Darwich (PlanetScale, 2026-12-16)
- **원문 URL**: https://planetscale.com/blog/go-vs-rust
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. 왜 다시 Go와 Rust인가: 컴파일과 정적 타입의 힘
- 과거에는 개발자 속도를 위해 머신 효율을 희생했지만, 최근에는 Python·PHP·Ruby 기반 프로덕션 시스템을 Go나 Rust 같은 컴파일 언어로 재작성하는 흐름이 뚜렷합니다.
- Anthropic이 Messages API를 Python에서 Rust로 이전했을 때 요청당 **CPU 약 70%, 메모리 80% 이상**을 절감했고, Laravel Cloud 벤치마크에서도 초당 요청 수가 **PHP 97 → Go 1,294 → Rust 1,774**로 뛰었습니다.
- 두 언어 모두 실행 시점의 인터프리터 해석·동적 타입 조회 없이 **네이티브 기계어 컴파일**과 **정적 타입 바이트 오프셋**을 컴파일 타임에 확정하기 때문입니다.

### 2. 컴파일러와 바이너리 구조 (빌드 속도 3배 차이의 이유)
- Laravel Cloud 벤치마크에서 콜드 빌드는 **Go 1분 4초 vs Rust 3분 1초**로 3배 차이가 났습니다.
- **Go**: LLVM을 쓰지 않고 자체 컴파일러(`cmd/compile`)와 간결한 문법으로 빠르게 빌드하며, 바이너리에 GC·고루틴 스케줄러를 담당하는 **Go 런타임**을 함께 내장합니다. 단독 프로세스에는 유리하지만 Postgres(`fork()`)처럼 외부 호스트 프로세스에 직접 임베딩하기는 까다롭습니다.
- **Rust**: `rustc` 빌림 검사(Borrow Checker)와 **LLVM**의 다단계 최적화를 선행한 뒤, 런타임이 없는 베어 바이너리를 생성합니다. 덕분에 `pgrx`처럼 Postgres C 확장 내부에도 자연스럽게 임베딩할 수 있습니다.

### 3. 메모리 관리: 이스케이프 분석 + GC vs 소유권
- **Go**: 컴파일 타임 **이스케이프 분석**(`go build -gcflags=-m`)으로 함수 밖으로 주소가 빠져나가는 변수를 힙으로 옮기고, 런타임 동시 마크-앤-스위프 GC가 회수합니다. CPU를 아끼기 위해 기본적으로 라이브 메모리의 **2배(`GOGC`)**까지 힙 성장을 허용하고, 최소 **2분 주기**로 GC를 강제해 Discord Read States 사례처럼 대규모 인메모리 캐시 환경에서 간헐적 레이턴시 스파이크가 생길 수 있습니다.
- **Rust**: GC 없이 컴파일 타임 **소유권·빌림 규칙**으로 댕글링 포인터(`E0515`)를 차단하고 해제 코드를 직접 삽입합니다. 컴파일 단계에서 비용을 치르는 대신 메모리 사용량이 예측 가능하고 GC 중단이 없습니다.

### 4. 동시성과 데이터 레이스: 고루틴 vs Tokio & 컴파일 검증
- **Go**: 별도 `async/await`나 외부 라이브러리 없이 `go` 키워드만으로 **2 KB 스택**에서 시작하는 고루틴을 수만 개 생성하고, 내장 스케줄러가 소수 OS 스레드에 매핑합니다. 다만 데이터 레이스는 컴파일러가 막지 않으므로 `go test -race`와 `sync.Mutex`로 테스트·방어해야 합니다.
- **Rust**: 기본 `std::thread::spawn`은 스레드당 **2 MB** 가상 스택을 예약해 대규모 동시성에는 `Tokio` 같은 외부 `async/await` 런타임을 사용합니다. 대신 가변 빌림 규칙으로 데이터 레이스를 **컴파일 에러(`E0499`)** 단계에서 원천 차단합니다.

### 5. 언제 무엇을 선택할까 (PlanetScale 실전 기준)
- **Go**: 네트워크 서비스, API, CLI, 프록시, 분산 시스템처럼 **빠른 빌드**와 **간편한 동시성**이 중요한 영역 (PlanetScale 사례: **Vitess**, **Neki**)
- **Rust**: 엄격한 **p99 레이턴시**, 제한된 **RAM**, 고부하 CPU 작업, 또는 Postgres 같은 C 프로그램 임베딩 (PlanetScale 사례: **TIN**, **Lead**)
- 두 언어의 우열이 아니라 **비용을 런타임(Go)에 지불할지, 컴파일 타임(Rust)에 지불할지** 문제에 맞춰 도구를 고르는 것이 핵심입니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 5부작 타래 초안
- [x.md](./x.md) — X(구 트위터) 단문 + 타래 초안 (추천 첨부 4장 포함)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 7장)

> **아트 디렉션**: *Risograph / Indie Zine* (따뜻한 오프화이트 리소그래프 지면 `#F7F3EA` + 차콜·Go 틸·Rust 버밀리온 3색 잉크 + `1px` 구분선 + 손그림 리소 스타일의 공식 Go Gopher) — Nano Banana(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — Go vs Rust, 내부 동작 원리로 보는 선택 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_why_compiled.png` | 배경 & 벤치마크 — Anthropic · Laravel Cloud 수치와 정적 컴파일 | ![02_why_compiled](./images/02_why_compiled.png) |
| 03 | `images/03_compiler_binary.png` | 컴파일러 & 바이너리 — 빌드 속도 3배 차이와 런타임 유무 | ![03_compiler_binary](./images/03_compiler_binary.png) |
| 04 | `images/04_memory.png` | 메모리 관리 — Go 이스케이프 분석·GC vs Rust 소유권 | ![04_memory](./images/04_memory.png) |
| 05 | `images/05_concurrency.png` | 동시성 & 안전성 — 고루틴(2 KB) vs Tokio & 데이터 레이스 | ![05_concurrency](./images/05_concurrency.png) |
| 06 | `images/06_when_to_pick.png` | 실전 선택 기준 — Go vs Rust 용도 및 PlanetScale 사례 | ![06_when_to_pick](./images/06_when_to_pick.png) |
| 07 | `images/07_outro.png` | 핵심 요약 — 런타임 vs 컴파일 타임 비용 & 커뮤니티 질문 | ![07_outro](./images/07_outro.png) |

---

## 원문 & 코드 하이라이트 (`highlights/`, Threads · X 타래 병행 첨부용)

| 순서 | 파일 | 종류 | 내용 | 미리보기 |
| :---: | :--- | :--- | :--- | :--- |
| 01 | `highlights/01_excerpt_benchmarks_dark.png` | 원문 형광펜 클립 (다크) | Anthropic CPU/메모리 절감, Laravel Cloud 벤치마크 & 콜드 빌드 3배 원문 발췌 | ![01_excerpt_benchmarks_dark](./highlights/01_excerpt_benchmarks_dark.png) |
| 02 | `highlights/02_excerpt_tradeoffs_dark.png` | 원문 형광펜 클립 (다크) | Go 이스케이프 분석, 런타임 vs 베어 바이너리 & PlanetScale 실무 사례 발췌 | ![02_excerpt_tradeoffs_dark](./highlights/02_excerpt_tradeoffs_dark.png) |
| 03 | `highlights/03_code_escape_card.png` | 코드 하이라이트 카드 (`4:5`) | Go 이스케이프 분석(`&u`, `go worker`) vs Rust Borrow Checker(`E0499`) 비교 | ![03_code_escape_card](./highlights/03_code_escape_card.png) |
