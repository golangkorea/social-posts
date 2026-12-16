# social-posts

GDG Golang Korea 공식 소셜 미디어 포스팅 텍스트 및 카드뉴스 이미지 아카이브 저장소입니다.

## 폴더 구조 및 네이밍 규칙

- 모든 포스팅 자료는 **작성/발행 기준 날짜(`YYYY-MM-DD/`)** 폴더 아래에 정리합니다.
- 각 날짜 폴더 구성 예시:
  - `README.md`: 원문 메타데이터, 핵심 요약, 채널별 파일 목록 및 카드뉴스 프리뷰
  - `instagram.md`: 인스타그램 피드 캐러셀 캡션, 스토리 문구 및 해시태그
  - `threads.md`: Threads 타래(`1/N` ~ `N/N`) 초안
  - `x.md`: X(Twitter) 단문 및 타래 초안
  - `facebook_linkedin.md`: Facebook 페이지 및 LinkedIn 공유용 상세 본문
  - `images/`: 게시글 주제별 맞춤 아트 디렉션으로 제작된 카드뉴스 PNG (`01_*.png` ~ `0N_*.png`)

## 재사용 카드뉴스 생성 스킬

이 저장소에는 게시글 주제마다 어울리는 고유한 아트 디렉션(Editorial Print, Blueprint, Risograph, Swiss Minimal 등)과 **Anti-AI-Slop** 원칙, 공식 Go Gopher 레퍼런스를 적용해 카드뉴스와 4개 채널 원고를 제작하는 워크스페이스 스킬이 포함되어 있습니다.

- 스킬 정의: [.agents/skills/gdg-golang-card-news/SKILL.md](./.agents/skills/gdg-golang-card-news/SKILL.md)
- 아트 디렉션 가이드: [.agents/skills/gdg-golang-card-news/references/design-system.md](./.agents/skills/gdg-golang-card-news/references/design-system.md)
- 보조 HTML→PNG 렌더러(선택): [.agents/skills/gdg-golang-card-news/scripts/render_cards.py](./.agents/skills/gdg-golang-card-news/scripts/render_cards.py)

## 아카이브 목록

| 날짜 | 주제 | 원문 링크 | 폴더 |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Go Contributions in the LLM Era (LLM 시대의 Go 기여 원칙) | [go.dev/blog/llm-era](https://go.dev/blog/llm-era) | [2026-12-15](./2026-12-15/) |
