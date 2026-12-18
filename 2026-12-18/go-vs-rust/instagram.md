# Instagram 포스팅 원고 (`@golang.korea`)

- **첨부 이미지 (캐러셀 7장, `4:5` · `1080×1350`)**: `images/01_cover.png` ~ `images/07_outro.png`
- **업로드 팁**: 인스타 업로드 화면 좌측 하단 비율 확장 버튼(`<>`)을 눌러 `1:1` 대신 `4:5` 원본 비율로 선택해 올려주세요 (좌우 `34px` 안전 여백이 있어 `3:4` 프로필 그리드에서도 글자가 잘리지 않습니다).
- **원문 링크**: https://planetscale.com/blog/go-vs-rust (프로필 링크 `golangkorea.github.io/social` 안내)

---

## 복붙용 피드 본문

요즘 백엔드·인프라 팀들이 Python이나 PHP 대신 Go와 Rust를 선택하는 이유는 단순한 유행이 아닙니다.
PlanetScale 엔지니어링 블로그에 올라온 「Go vs Rust: What happens under the hood」는 두 언어가 컴파일·메모리·동시성에서 어떻게 다른 트레이드오프를 택했는지 내부 동작 원리로 명쾌하게 비교합니다.

핵심 포인트를 7장 카드뉴스로 정리했습니다.

1. 왜 다시 Go와 Rust인가
Anthropic이 Messages API를 Python에서 Rust로 옮기자 요청당 CPU는 약 70%, 메모리는 80% 이상 줄었습니다. Laravel Cloud 벤치마크에서도 초당 요청 수가 PHP 97, Go 1,294, Rust 1,774로 나타났습니다. 네이티브 기계어 컴파일과 정적 타입 오프셋 계산이 만드는 기본 체력 차이입니다.

2. 빌드 속도 3배 차이와 바이너리 구조
Go는 LLVM 없이 자체 컴파일러(cmd/compile)로 빠르게 빌드하고(1분 4초) GC·스케줄러 런타임을 바이너리에 포함합니다. 반면 Rust는 rustc 빌림 검사와 LLVM 최적화를 거쳐(3분 1초) 런타임 없는 베어 바이너리를 만들어 Postgres(pgrx) 같은 C 프로세스 안에도 직접 임베딩할 수 있습니다.

3. 메모리와 동시성: 비용을 언제 지불할 것인가
- Go: 이스케이프 분석 + 동시 GC로 개발 속도가 빠르고, go 키워드만으로 2 KB 스택의 고루틴을 띄웁니다. 대신 힙 여유(기본 2배, 2분 주기 GC)와 -race 테스트 습관이 필요합니다.
- Rust: 소유권·Borrow Checker가 댕글링 포인터와 데이터 레이스(E0499)를 컴파일 단계에서 막고 GC 없는 예측 가능한 메모리를 제공합니다. 대규모 동시성에는 Tokio 같은 async 런타임을 활용합니다.

PlanetScale 역시 Vitess·Neki는 Go로, Postgres 검색 확장 TIN·Lead는 Rust로 운영하며 문제에 맞는 도구를 고른다고 강조합니다.

여러분 팀에서 Go와 Rust 중 하나를 고를 때 가장 결정적인 기준은 무엇인가요? 댓글로 경험을 들려주세요.

원문 블로그(planetscale.com/blog/go-vs-rust)와 GDG Golang Korea 공식 채널은 프로필 링크에서 확인하실 수 있습니다.

#Golang #Go언어 #Rust #GDGGolangKorea #백엔드개발자 #시스템프로그래밍 #성능최적화 #개발자커뮤니티

---

## Instagram 스토리 티저 문구 (링크 스티커용)

- 상단 문구: `PlanetScale이 정리한 Go vs Rust 내부 동작`
- 하단 문구: `컴파일·GC·고루틴까지 7장 카드뉴스로 비교해 봤어요`
- 링크 스티커 URL: `https://planetscale.com/blog/go-vs-rust`
