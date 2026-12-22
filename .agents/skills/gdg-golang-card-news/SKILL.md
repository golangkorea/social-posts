---
name: gdg-golang-card-news
description: Creates date-organized GDG Golang Korea social media posts (Instagram, Threads, X, Facebook/LinkedIn) and bespoke, anti-AI-slop editorial card news PNGs tailored to each article's mood using Nano Banana (`image-generator`) with authentic Go Gopher references (plus optional HTML/Chrome rendering). Use whenever the user asks to turn a Go blog post, release note, GitHub repo, or tech article into card news or social posts for GDG Golang Korea.
---

# GDG Golang Korea Card News & Social Post Skill

## Core Philosophy

1. **게시글마다 어울리는 고유한 아트 디렉션 (No Cookie-Cutter Templates)**:
   - 모든 포스팅에 똑같은 템플릿(예: DevFest 고정 스타일)을 재활용하지 않습니다.
   - 글의 성격(에세이, 성능/런타임 분석, 신규 릴리즈, 오픈소스 도구 소개, 커뮤니티 소식)에 맞춰 매번 **가장 잘 어울리는 인쇄·에디토리얼 아트 디렉션**을 새로 선정합니다.
2. **Anti-AI-Slop (AI 티 완벽 제거)**:
   - 전형적인 “AI 다크 네온 슬롭” 요소를 원천 금지합니다:
     - ❌ 다크 네이비(`#0B192C`) + 빛나는 시안/네온 테두리(`glow`)
     - ❌ 반짝이 별(`✦`, `✨`), 빛나는 로봇/홀로그램, 글래스모피즘 둥근 박스 남발
     - ❌ 3D 플라스틱 광택 렌더링, 과한 그라데이션
   - 대신 실제 매거진·인쇄물·스튜디오 문법(매트 종이 질감, 2~3색 절제된 인쇄 잉크, 얇은 `1px` 구분선, 넉넉한 여백, 손그림/리소그래프/도면 스타일의 공식 Go Gopher 스팟 일러스트)을 사용합니다.
3. **공식 Go Gopher 캐릭터 일관성**:
   - `assets/gophers/gopher_official.png` (Renee French 원작 기준)을 반드시 레퍼런스로 함께 전달해, 햄스터나 비버가 아닌 **진짜 Go Gopher**가 글의 내용에 맞는 재치 있는 포즈로 등장하도록 합니다.

---

## Workflow

### Step 1. 원문 분석 & 팩트 추출
1. 제공된 URL의 실제 원문을 직접 읽어 정확한 숫자, 날짜, 인용구, 핵심 논점을 추출합니다.
2. 글의 분량과 밀도에 맞춰 **동적 `5~10장`** 스토리보드를 설계합니다 (슬라이드당 핵심 메시지 1개 원칙, 한글 문구는 짧고 선명하게 유지, 실용 상한 10장):
   - **5~6장**: 짧은 단신, 밋업·행사 안내, 단일 기능/도구 소개
   - **7~8장**: 일반 공식 블로그 에세이·정책 정리, 마이너 릴리즈 요약
   - **9~10장**: 아키텍처 비교, 보안·프로토콜 전환 가이드, 코드·벤치마크가 많은 심층 기술 분석

### Step 2. 게시글 맞춤 아트 디렉션 선정
`references/design-system.md`의 아트 디렉션 카탈로그에서 이번 글에 가장 잘 어울리는 1가지를 선택(또는 맞춤 조합)합니다:
- **Editorial Print / Monograph** (에세이·정책·회고): 따뜻한 매트 종이 + 과슈/잉크 손그림 Gopher + `1px` 구분선 (*The New Yorker × Stripe Press* 톤)
- **Architectural Blueprint / Drafting** (컴파일러·런타임·GC·성능 딥다이브): 제도판/모눈종이 + 기술 도면 펜화 Gopher
- **Risograph / Indie Zine** (신규 Go 릴리즈·CLI/오픈소스 소개): 2~3색 매트 리소그래프 판화 질감 + 대담한 에디토리얼 타이포
- **Swiss Typographic Minimal** (속보·통계·비교 브리핑): 절제된 여백 + 초대형 숫자 타이포 + 미니멀 라인 일러스트
- **Warm Studio Craft** (커뮤니티 밋업·후기): 따뜻한 자연광 종이/노트 질감 + 포근한 스케치

### Step 3. 날짜별 폴더 & 게시글 본문 `.md` 작성 (필수 산출물)
카드뉴스 이미지만 만들지 말고, **각 소셜 채널에 바로 복사·붙여넣기해 올릴 수 있는 게시글 원고 `.md` 파일을 반드시 함께 작성**합니다.

`YYYY-MM-DD/` 폴더(같은 날짜에 2건 이상 올릴 때는 `YYYY-MM-DD/<slug>/`, 예: `2026-12-18/go-256ecc-pqc/`, `2026-12-18/go-vs-rust/`)를 생성하고 아래 문서를 작성합니다:
- `post.json`: GitHub Pages 아카이브 빌드용 메타데이터 (`date`, `slug`, `title`, `summary`, `source_title`, `source_author`, `source_date`, `source_url`, `art_direction`, `social_links[]`)
- `README.md`: 원문 메타데이터, 핵심 요약, 선택한 아트 디렉션, 채널 원고 링크, 이미지 미리보기 표
- `instagram.md`: 복붙용 피드 캡션 + 해시태그 + 프로필 링크 CTA (`golangkorea.github.io/social`) + `4:5` 원본 비율 업로드 안내 + 스토리 티저 문구
- `threads.md`: 3~8부작 대화형 타래 + 마지막 링크 단독 스레드 (`@golang.korea`; 외부 링크는 본문/이미지 타래에 묶지 않고 링크당 1개씩 별도 무이미지 답글로 분리. **모든 카드뉴스 스레드는 `highlights/` 원문·코드 하이라이트를 필수 생성해 각 `[k/N]` 타래 헤더에 `images/` + `highlights/` 페어링 조합을 반드시 명시**)
- `x.md`: 단문(옵션 A, 무료 계정 280 가중 글자 이하 + 추천 4장) + 연속 타래(옵션 B; 타래에서는 외부 링크를 본문/이미지 트윗에 넣지 않고 링크당 1개씩 별도 무이미지 트윗으로 분리. **각 트윗당 최대 4장 한도 내에서 `images/` + `highlights/` 원문·코드 하이라이트 페어링을 필수로 명시**)
- `facebook_linkedin.md`: Facebook 페이지(`facebook.com/gdggo`) & LinkedIn(`company/gdg-golang-korea`) 복붙용 상세 본문

**게시글 `.md` 작성 원칙 (Anti-AI-Copy)**:
- `## 복붙용 본문` 내부에는 인스타·스레드·페북·링크드인에서 그대로 노출되는 **마크다운 문법(`**굵게**`, `###` 등)을 넣지 않습니다.**
- `🤯👉📌1️⃣2️⃣✅⚠️` 같은 전형적인 AI 이모지 도배를 피하고, GDG Golang Korea 운영진이 개발자 커뮤니티에 담백하게 공유하는 자연스러운 한국어 톤으로 씁니다.
- "어제/오늘" 같은 시점 의존 표현 대신 원문 발행일이나 "최근" 표현을 사용해 언제 발행해도 어색하지 않게 합니다.
- **타래 링크 단독 분리 원칙 (Threads · X)**: 타래(스레드)로 발행할 때는 이미지가 첨부된 본문 글에 외부 링크를 넣거나 여러 URL을 한 글에 묶지 않습니다. 웹 아카이브, GitHub, 원문 블로그 등 외부 링크는 본문/이미지 타래가 끝난 뒤 **링크 1개당 별도 무이미지 스레드(트윗)로 하나씩 분리**해 링크 미리보기 카드(OG 카드) 노출, 도달률, 글자 수 여유를 확보합니다.

### Step 4. Nano Banana (`image-generator`) 2단계 앵커 생성
1. **1단계 — 커버(`01_cover`) 먼저 단독 생성**:
   - `assets/gophers/gopher_official.png`를 캐릭터 레퍼런스로 전달하고, Step 2의 아트 디렉션과 Anti-AI-Slop 금지 규칙을 명시해 `01_cover`를 생성합니다.
   - 생성된 `01_cover`를 `read_file`로 직접 검수해 **AI 티가 없는지, 한글 오탈자가 없는지, Gopher가 귀엽고 정확한지** 확인합니다.
2. **2단계 — 본문(`02`~`0N`) 병렬 생성**:
   - 확정된 `01_cover` 이미지(스타일·종이·잉크·타이포 앵커)와 `gopher_official.png`(캐릭터 앵커) **둘 다** 레퍼런스로 전달해 나머지 슬라이드를 병렬 생성합니다.
   - 총 8~10장 분량일 때는 503 용량 제한을 피하기 위해 본문 슬라이드를 **4~5장씩 2배치로 나누어 병렬 생성**하고, 페이지 표기는 2자리 0-패딩(`01 / 10`..`10 / 10`)을 사용합니다.
   - 각 슬라이드의 Gopher는 해당 장의 메시지에 맞는 재치 있는 상황(예: 서류 더미, 저울, 청사진, 빨간 교정 연필, 커피잔 등)으로 연출합니다.
3. **PNG 정규화 · `4:5` (`1080×1350`) 리프레이밍 · 전수 검수 (필수)**:
   - 모든 이미지를 `YYYY-MM-DD/images/01_*.png` (또는 `YYYY-MM-DD/<slug>/images/01_*.png`)로 저장/변환(`sips -s format png`)합니다.
   - 인스타그램 피드(`4:5`, `1080×1350`)와 프로필 그리드(`3:4`, 중앙 `1012×1350`) 모두에서 잘림이나 화질 저하가 없도록, Nano Banana 출력(`3:4` `864×1152`)에 대해 `scripts/frame_instagram_4x5.py --dir <images_dir> --mode <grid|mirror>`를 실행해 **최종 `1080×1350` PNG (좌우 `34px` 그리드 안전 여백)**로 맞춥니다.
   - **모든 장을 `read_file`로 직접 열어** 한글 오탈자, 잘림, 경계선 이음새, 톤 일관성을 검수하고, 문제가 있는 장만 재생성합니다.
4. **원문 형광펜 하이라이트(`highlights/`) & 코드 하이라이트 카드 (필수 산출물)**:
   - **모든 카드뉴스 포스트(주간·월간·단건 포함)는 Threads·X 타래 페어링용 `highlights/` PNG 3~6장을 반드시 함께 제작**합니다.
   - 코드 스니펫, 기호(`{}`, `:=`, `~T`), 영문/핵심 원문 발췌처럼 오탈자 0%가 중요한 슬라이드는 `scripts/render_highlights.py --spec <highlights.json> --out <post_dir>/highlights` (Headless Chrome)로 렌더링합니다:
     - `type: "excerpt"` (`theme: "dark"` 기본 또는 `"light"`/`"editorial"`): 원문 단락과 노란 형광펜 마커를 선명하게 캡처 (`format: "clip"`은 X·Threads·LinkedIn용 자동 높이, `format: "card"`는 인스타 `1080×1350` 세로형).
     - `type: "code"` (`format: "card"`, `1080×1350`): Go/Rust 구문 강조 + 특정 줄/구문 노란 형광펜 강조 + 해당 포스트의 아트 디렉션 팔레트(`editorial`, `swiss`, `risograph`, `craft`, `blueprint`)와 폴리오 바를 일치시켜 캐러셀(`images/`)이나 `highlights/`에 자연스럽게 통합.
   - Nano Banana 3 카드뉴스(`images/`) 내부에서도 짧은 핵심 수치나 문구에는 과도한 네온이 아닌 매트 형광펜 마커 스트로크(`#F6E27A`)를 절제해 사용할 수 있습니다.
   - 생성한 `highlights/` PNG는 모두 `read_file`로 전수 검수하고, `threads.md`·`x.md` 타래에 요약 카드(`images/`)와 반드시 페어링해 첨부 가이드를 명시하며, `README.md`에도 `## 원문 & 코드 하이라이트` 미리보기 표를 필수로 추가합니다.

> **참고 (선택)**: 코드 스니펫이나 복잡한 표가 많아 픽셀 단위 HTML 렌더링이 꼭 필요한 게시물은 `scripts/render_cards.py` 또는 `scripts/render_highlights.py` (Headless Chrome)를 함께 사용합니다.

### Step 5. 루트 아카이브 갱신
- 루트 `README.md`의 아카이브 테이블에 새 날짜 항목을 추가합니다.
- 사용자가 요청하기 전에는 원격 저장소에 푸시하지 않고, 검수할 수 있도록 파일 링크를 안내합니다.
