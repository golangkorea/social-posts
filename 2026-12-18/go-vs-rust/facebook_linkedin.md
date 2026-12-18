# Facebook & LinkedIn 포스팅 원고

- **대상 채널**:
  - Facebook 페이지: `facebook.com/gdggo`
  - LinkedIn 공식 페이지: `linkedin.com/company/gdg-golang-korea/`
  - LinkedIn 커뮤니티 그룹: `linkedin.com/groups/14515625/`
- **첨부 이미지**: `images/01_cover.png` ~ `images/07_outro.png` (전체 7장)

---

## 복붙용 본문

Go vs Rust: 내부 동작 원리로 보는 선택 기준 (PlanetScale 엔지니어링 블로그 요약)

최근 많은 엔지니어링 팀이 Python, PHP, Ruby 기반 핵심 시스템을 Go나 Rust로 재작성하고 있습니다. PlanetScale의 Ahmed Darwich가 2026년 12월 16일 공개한 「Go vs Rust: What happens under the hood」는 두 언어가 컴파일, 메모리 관리, 동시성에서 내부적으로 어떻게 다르게 작동하는지 구체적인 수치와 코드로 짚어줍니다.

1. 컴파일 언어 + 정적 타입이 만드는 기본 성능 격차
Anthropic이 Messages API를 Python에서 Rust로 전환했을 때 요청당 CPU는 약 70%, 메모리는 80% 이상 감소했습니다. Laravel Cloud 벤치마크에서도 초당 요청 수가 PHP 97건, Go 1,294건, Rust 1,774건으로 큰 차이를 보였습니다. 실행 시점마다 인터프리터가 바이트코드를 해석하고 동적 타입을 조회하는 대신, 빌드 시점에 네이티브 기계어와 구조체 필드 오프셋을 확정하기 때문입니다.

2. 컴파일러와 바이너리: 왜 빌드 속도가 3배 차이 날까
Laravel Cloud 벤치마크 기준 콜드 빌드는 Go 1분 4초, Rust 3분 1초였습니다.
- Go는 LLVM을 쓰지 않고 자체 컴파일러(cmd/compile)와 간결한 문법으로 빠르게 빌드하며, 바이너리에 GC와 고루틴 스케줄러를 담당하는 Go 런타임을 내장합니다. Go가 프로세스를 단독 제어할 때는 최적의 구성을 제공하지만, Postgres처럼 fork()로 연결마다 프로세스를 복제하는 C 호스트 안에 직접 임베딩하기는 어렵습니다.
- Rust는 rustc의 빌림 검사와 LLVM의 다단계 최적화를 선행하는 대신 런타임 없는 베어 바이너리를 출력합니다. 덕분에 pgrx 프레임워크처럼 Postgres 확장으로도 자연스럽게 결합할 수 있습니다.

3. 메모리 관리: 이스케이프 분석 + GC vs 소유권
- Go는 컴파일 타임 이스케이프 분석(go build -gcflags=-m)으로 힙에 둘 변수를 판단하고, 런타임 동시 마크-앤-스위프 GC가 회수합니다. CPU 부하를 줄이기 위해 힙을 라이브 메모리의 약 2배(GOGC)까지 허용하고 최소 2분마다 GC를 강제하는데, Discord의 Read States 사례처럼 대규모 인메모리 캐시를 두면 주기적인 지연·CPU 스파이크가 나타날 수 있습니다.
- Rust는 GC 없이 소유권과 Borrow Checker로 댕글링 포인터(E0515)를 컴파일 타임에 막고 해제 코드를 직접 삽입해, 예측 가능한 메모리 사용량과 일관된 레이턴시를 얻습니다.

4. 동시성과 데이터 레이스: 런타임 검증 vs 컴파일 검증
- Go는 go 키워드만으로 2 KB 스택의 경량 고루틴을 수만 개 띄우고 내장 스케줄러로 처리합니다. 다만 데이터 레이스는 컴파일이 허용하므로 go test -race와 sync.Mutex로 철저히 검증해야 합니다.
- Rust는 기본 std::thread::spawn이 스레드당 2 MB 스택을 예약해 대규모 동시성에는 Tokio 같은 외부 async/await 런타임을 사용합니다. 대신 가변 빌림 규칙으로 데이터 레이스를 컴파일 에러(E0499)로 차단합니다.

PlanetScale 역시 어느 한쪽의 승리가 아니라 문제에 맞는 도구 선택을 강조합니다. 실제로 PlanetScale은 Vitess와 Neki를 Go로, Postgres 전문 검색 확장 TIN과 Lead를 Rust로 개발해 함께 운영하고 있습니다. 네트워크 서비스·API·CLI·분산 시스템에는 빠른 빌드와 간편한 동시성을 지닌 Go가, 엄격한 p99 레이턴시·제한된 RAM·C 임베딩 환경에는 Rust가 강점을 발휘합니다.

여러분 팀에서는 신규 서비스를 설계할 때 Go와 Rust 중 어떤 기준으로 선택하시나요?

원문 읽기: https://planetscale.com/blog/go-vs-rust

#Golang #Go언어 #Rust #GDGGolangKorea #백엔드개발자 #시스템프로그래밍 #성능최적화 #아키텍처 #개발자커뮤니티
