# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 5개 연속 스레드(타래), 각 글에 아래 추천 카드 + 원문/코드 하이라이트(`highlights/`) 페어링 첨부
- **원문 링크**: 마지막 타래(5/5)에 배치

---

## [1/5] 훅 + 왜 다시 Go와 Rust인가 (`images/01_cover.png`, `images/02_why_compiled.png`, `highlights/01_excerpt_benchmarks_dark.png`)

PlanetScale 엔지니어링 블로그에 올라온 「Go vs Rust: What happens under the hood」를 정리했습니다.

Anthropic이 Messages API를 Python에서 Rust로 옮기자 요청당 CPU -70%, 메모리 -80%+를 절감했고, Laravel Cloud 벤치마크에서도 초당 요청 수가 PHP 97 → Go 1,294 → Rust 1,774로 뛰었습니다.
두 언어 모두 네이티브 기계어 컴파일 + 정적 타입 오프셋 계산이라는 탄탄한 기반을 공유하기 때문입니다.

---

## [2/5] 컴파일러 & 바이너리 구조 (`03_compiler_binary.png`)

하지만 같은 컴파일 언어라도 빌드 속도와 바이너리 속살은 완전히 다릅니다.

Laravel 벤치마크 기준 콜드 빌드는 Go 1분 4초 vs Rust 3분 1초로 3배 차이였습니다.
Go는 LLVM 없이 자체 컴파일러(cmd/compile)로 빠르게 빌드하고 GC·스케줄러 런타임을 내장합니다.
반면 Rust는 빌림 검사와 LLVM 최적화를 거쳐 런타임 없는 베어 바이너리를 만들기 때문에 Postgres(pgrx) 같은 C 프로세스 안에도 직접 임베딩할 수 있습니다.

---

## [3/5] 메모리 관리 방식 (`images/04_memory.png`, `highlights/03_code_escape_card.png`)

메모리 관리에서도 철학이 극명하게 갈립니다.

Go는 컴파일 타임 이스케이프 분석(go build -gcflags=-m)으로 힙 이동을 정하고 동시 GC가 회수합니다. CPU를 아끼려 힙을 기본 2배(GOGC)까지 키우고 최소 2분마다 GC를 돌리기에, 큰 인메모리 캐시를 두면 간헐적 레이턴시 스파이크가 생길 수 있습니다.
Rust는 소유권과 Borrow Checker가 컴파일 시점에 댕글링 포인터를 막고 해제 코드를 심어주므로, GC 중단 없이 예측 가능한 메모리를 씁니다.

---

## [4/5] 동시성과 데이터 레이스 (`05_concurrency.png`)

동시성 처리 역시 "편리함 vs 컴파일 검증" 구도입니다.

Go는 go 키워드만으로 2 KB 스택의 고루틴을 수만 개 실행하고 내장 스케줄러가 처리합니다. 대신 데이터 레이스는 컴파일러가 막지 않아 go test -race와 Mutex로 직접 챙겨야 합니다.
Rust는 기본 OS 스레드가 2 MB 스택을 쓰기 때문에 대규모 동시성에는 Tokio async/await 런타임을 쓰며, 가변 빌림 규칙으로 데이터 레이스를 컴파일 에러(E0499)로 원천 차단합니다.

---

## [5/5] 실전 선택 기준 & 원문 링크 (`images/06_when_to_pick.png`, `images/07_outro.png`, `highlights/02_excerpt_tradeoffs_dark.png`)

결국 승자는 없고 "비용을 언제 지불할 것인가"의 문제입니다.

- Go: 네트워크 서비스, API, CLI, 프록시, 분산 시스템 (빠른 빌드와 간편한 동시성 → PlanetScale의 Vitess, Neki)
- Rust: 엄격한 p99 레이턴시, 빠듯한 RAM, C 임베딩 (컴파일 타임 검증 → PlanetScale의 TIN, Lead)

여러분 팀에서 Go와 Rust를 선택하는 가장 결정적인 기준은 무엇인가요?

원문 보기: https://planetscale.com/blog/go-vs-rust
