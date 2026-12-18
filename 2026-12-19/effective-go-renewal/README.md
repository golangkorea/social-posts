# 2026-12-19 · Effective Go 한국어판 전면 리뉴얼: Go 1.26 최신화 & 신규 웹 뷰어 오픈

## 메타데이터

- **정리일**: 2026-12-19
- **원문 제목**: 효과적인 Go 프로그래밍 (Effective Go 한국어판)
- **원문 작성**: GDG Golang Korea (2026-12-18)
- **원문 URL**: https://github.com/golangkorea/effective-go
- **웹 문서**: https://golangkorea.github.io/effective-go/
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. Go 1.26 기준, 19개 문서 전면 정비
- 오랫동안 많은 한국 Go 개발자들의 필독서 역할을 해온 `golangkorea/effective-go` 한국어 번역의 19개 전체 문서를 최신 Go 1.26 기준으로 일괄 정비했습니다.
- 오래된 `golang.org` 참조 링크를 공식 `go.dev` 경로로 전수 현행화하고, 오탈자·어색한 번역문·깨진 앵커를 교정했습니다.
- Go 1.22 이후 변경된 `for` 루프 변수 스코프(`LoopvarExperiment` 안내) 등 최신 Go 동작에 맞춰 예문과 주석을 다듬었습니다.

### 2. Go로 직접 구축한 신규 GitHub Pages 정적 웹 뷰어
- 기존 레거시 GitBook 환경을 벗어나 **Go 1.26 기반 자체 정적 사이트 생성기(`cmd/sitegen`)**를 새롭게 도입했습니다.
- Goldmark 마크다운 파서와 Chroma 문법 강조를 적용해 가독성 높은 코드 하이라이팅을 제공하며, `main` 브랜치에 반영될 때마다 GitHub Actions를 통해 `golangkorea.github.io/effective-go/`로 자동 빌드·배포됩니다.

### 3. 개발자 친화적 읽기 UX 및 핵심 16개 장 구성
- **문서 UX 개선**: `⌘K` 또는 `/` 단축키로 즉시 문서를 찾는 클라이언트 검색 모달, 라이트·다크 테마 전환, 상단 읽기 진행률 바, 한 번에 쭉 읽는 `전체 보기(/all/)`, `용어집(/glossary/)`, 모바일 목차 드로어를 지원합니다.
- **핵심 16개 장**: 소개·포맷팅·주석·명칭·세미콜론·제어구조·함수부터 데이터(슬라이스·맵)·초기화·메서드·인터페이스·공백 식별자·임베딩, 그리고 동시성(고루틴·채널)·에러(`panic`·`recover`)·웹 서버까지 Go다운 코드 작성 원칙을 체계적으로 익힐 수 있습니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 4부작 타래 초안
- [x.md](./x.md) — X(구 트위터) 단문 + 타래 초안 (추천 첨부 4장 포함)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 6장)

> **아트 디렉션**: *Editorial Print / Monograph* (따뜻한 매트 아카이브 크림 종이 `#F4F0E8` + 딥 차콜·북 틸 `#007D9C`·교정 레드 `#B84A32` 잉크 + `1px` 구분선 + 손그림 잉크·과슈 스타일 공식 Go Gopher) — Nano Banana 3(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — Effective Go 한국어판 전면 리뉴얼 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_translation_update.png` | 번역 최신화 — Go 1.26 기준 19개 문서 전면 정비 | ![02_translation_update](./images/02_translation_update.png) |
| 03 | `images/03_new_viewer.png` | 신규 웹 뷰어 — Go 1.26 정적 사이트 생성기와 자동 배포 | ![03_new_viewer](./images/03_new_viewer.png) |
| 04 | `images/04_reading_ux.png` | 읽기 경험 — ⌘K 검색 · 다크 모드 · 전체 보기 · 용어집 | ![04_reading_ux](./images/04_reading_ux.png) |
| 05 | `images/05_chapters.png` | 16개 핵심 장 — 관용적인 Go를 익히는 목차 구성 | ![05_chapters](./images/05_chapters.png) |
| 06 | `images/06_outro.png` | 아웃트로 — 웹 문서 링크 & 기여 안내 | ![06_outro](./images/06_outro.png) |

---

## 원문 & 코드 하이라이트 (`highlights/`, Threads · X 타래 병행 첨부용)

| 순서 | 파일 | 종류 | 내용 | 미리보기 |
| :---: | :--- | :--- | :--- | :--- |
| 01 | `highlights/01_code_loopvar_card.png` | 코드 하이라이트 카드 (`4:5`) | `concurrency.md` Go 1.22+ `for req := range queue` 루프 변수 스코프 반영 코드 | ![01_code_loopvar_card](./highlights/01_code_loopvar_card.png) |
| 02 | `highlights/02_excerpt_concurrency_dark.png` | 원문 형광펜 클립 (다크) | `concurrency.md` 리뉴얼 원문 & Go 1.22 루프 변수 주석 발췌 | ![02_excerpt_concurrency_dark](./highlights/02_excerpt_concurrency_dark.png) |
