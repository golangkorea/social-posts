# social-posts

GDG Golang Korea 공식 소셜 미디어 포스팅 텍스트, 카드뉴스 이미지, 그리고 **GitHub Pages 아카이브 블로그**를 함께 관리하는 Go 1.27 기반 저장소입니다.

- **라이브 아카이브 (GitHub Pages)**: https://golangkorea.github.io/social-posts/
- **공식 링크 허브**: https://golangkorea.github.io/social/

---

## 폴더 구조 및 네이밍 규칙

- 모든 포스팅 자료는 **작성/발행 기준 날짜(`YYYY-MM-DD/`)** 폴더 아래에 정리합니다.
  - 단건 포스트: `YYYY-MM-DD/` 아래 바로 배치 (예: `2026-12-15/`)
  - 같은 날짜에 2건 이상: `YYYY-MM-DD/<slug>/` 하위 폴더로 구분 (소문자 영문·숫자·하이픈 조합, 예: `2026-12-18/go-256ecc-pqc/`, `2026-12-18/go-vs-rust/`)
- 각 포스트 폴더 구성:
  - `post.json`: GitHub Pages 블로그 빌드용 메타데이터 및 채널별 링크(`social_links[]`)
  - `README.md`: 원문 메타데이터, 핵심 요약, 채널별 파일 목록 및 카드뉴스 프리뷰
  - `instagram.md`: 인스타그램 피드 캐러셀 캡션, 스토리 문구 및 해시태그
  - `threads.md`: Threads 타래(`1/N` ~ `N/N`) 초안
  - `x.md`: X(Twitter) 단문 및 타래 초안
  - `facebook_linkedin.md`: Facebook 페이지 및 LinkedIn 공유용 상세 본문
  - `images/`: 게시글 주제별 맞춤 아트 디렉션으로 제작된 카드뉴스 PNG (`01_*.png` ~ `0N_*.png`)

---

## Go 정적 블로그 / 아카이브 사이트

`main.go`와 `internal/archive/` 패키지가 외부 의존성 없는 **순수 Go 1.27 표준 라이브러리**만으로 각 날짜 폴더(`YYYY-MM-DD/post.json`, `README.md`, `images/`, 채널 `.md`), 전역 푸터 설정(`data/site.json`), 그리고 [golangkorea/golang-news](https://github.com/golangkorea/golang-news)의 주간 번역 정리(`weekly/YYYY-MM-DD.md`) 및 월간 큐레이션(`issues/YYYY-MM.md`)을 읽어 `dist/`에 정적 사이트를 생성합니다.

- **홈 (`/`)**: 최신 포스트 하이라이트, 카드뉴스 표지 미리보기, 글별 소셜 링크, 전체 아카이브 목록, 최신 Golang News 주간·월간 큐레이션, GDG Golang Korea 전체 소셜 푸터
- **포스트 상세 (`/posts/YYYY-MM-DD/` 또는 `/posts/YYYY-MM-DD-<slug>/`)**: 글별 소셜 채널 링크, 카드뉴스 인터랙티브 캐러셀/확대 보기, 핵심 요약 본문
- **Golang News 아카이브 (`/news/`, `/news/YYYY-MM-DD/`, `/news/YYYY-MM/`)**: `golang-news` 원본을 그대로 유지한 채 빌드 시 주간/월간 필터·연도별 목록과 카테고리 목차·이슈 상세 페이지를 자동 생성

### 로컬 테스트 및 미리보기

```bash
# 단위 테스트 실행
go test -race -v ./...

# 정적 사이트 빌드 (dist/) - .golang-news 또는 ../golang-news 자동 탐색
go run . -out dist

# golang-news 경로를 직접 지정해 빌드
go run . -out dist -news-dir ../golang-news

# 빌드 후 로컬 HTTP 미리보기 서버 실행
go run . -out dist -serve :8080
```

`main` 브랜치에 푸시하거나 매일 정기 스케줄(`cron: '0 2 * * *'`)이 실행되면 [.github/workflows/deploy.yml](./.github/workflows/deploy.yml)가 `golangkorea/golang-news`를 `.golang-news/`로 체크아웃한 뒤 테스트(`go test -v ./...`)와 정적 빌드(`go run . -out dist -news-dir .golang-news`)를 거쳐 GitHub Pages에 자동 배포합니다.

---

## 재사용 카드뉴스 생성 스킬

이 저장소에는 게시글 주제마다 어울리는 고유한 아트 디렉션(Editorial Print, Blueprint, Risograph, Swiss Minimal 등)과 **Anti-AI-Slop** 원칙, 공식 Go Gopher 레퍼런스를 적용해 카드뉴스와 4개 채널 원고를 제작하는 워크스페이스 스킬이 포함되어 있습니다.

- 스킬 정의: [.agents/skills/gdg-golang-card-news/SKILL.md](./.agents/skills/gdg-golang-card-news/SKILL.md)
- 아트 디렉션 가이드: [.agents/skills/gdg-golang-card-news/references/design-system.md](./.agents/skills/gdg-golang-card-news/references/design-system.md)
- 보조 HTML→PNG 렌더러(선택): [.agents/skills/gdg-golang-card-news/scripts/render_cards.py](./.agents/skills/gdg-golang-card-news/scripts/render_cards.py)

---

## 아카이브 목록

| 날짜 | 주제 | 원문 링크 | 폴더 |
| :--- | :--- | :--- | :--- |
| 2026-12-19 | Golang News 정기 발행 재개 (매달 1일 한국어 Go 월간 큐레이션) | [github.com/golangkorea/golang-news](https://github.com/golangkorea/golang-news) | [2026-12-19/golang-news-reboot](./2026-12-19/golang-news-reboot/) |
| 2026-12-19 | Golang News 2026년 12월호 (리부트호 · Season 2) | [golang-news/issues/2026-12.md](https://github.com/golangkorea/golang-news/blob/master/issues/2026-12.md) | [2026-12-19/golang-news-2026-12](./2026-12-19/golang-news-2026-12/) |
| 2026-12-19 | Golang News 2026년 11월호 (Go 17주년 · json/v2 · 제네릭 컬렉션) | [golang-news/issues/2026-11.md](https://github.com/golangkorea/golang-news/blob/master/issues/2026-11.md) | [2026-12-19/golang-news-2026-11](./2026-12-19/golang-news-2026-11/) |
| 2026-12-19 | Go 언어 명세(golang-spec) 한국어판 Go 1.27 전면 리뉴얼 | [github.com/golangkorea/golang-spec](https://github.com/golangkorea/golang-spec) | [2026-12-19/golang-spec-renewal](./2026-12-19/golang-spec-renewal/) |
| 2026-12-19 | Effective Go 한국어판 전면 리뉴얼 (Go 1.26 최신화 & 웹 뷰어) | [github.com/golangkorea/effective-go](https://github.com/golangkorea/effective-go) | [2026-12-19/effective-go-renewal](./2026-12-19/effective-go-renewal/) |
| 2026-12-18 | Go vs Rust: What happens under the hood (내부 동작 원리로 보는 선택) | [planetscale.com/blog/go-vs-rust](https://planetscale.com/blog/go-vs-rust) | [2026-12-18/go-vs-rust](./2026-12-18/go-vs-rust/) |
| 2026-12-18 | Go, 256-bit ECC, and Post-Quantum Cryptography (Go 양자내성암호 전환 가이드) | [go.dev/blog/go-256ecc-pqc](https://go.dev/blog/go-256ecc-pqc) | [2026-12-18/go-256ecc-pqc](./2026-12-18/go-256ecc-pqc/) |
| 2026-12-15 | Go Contributions in the LLM Era (LLM 시대의 Go 기여 원칙) | [go.dev/blog/llm-era](https://go.dev/blog/llm-era) | [2026-12-15](./2026-12-15/) |
