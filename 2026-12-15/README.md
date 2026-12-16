# 2026-12-15 · LLM 시대의 Go 기여 (Go Contributions in the LLM Era)

## 메타데이터

- **정리일**: 2026-12-15
- **원문 제목**: Go Contributions in the LLM Era
- **원문 작성**: The Go team (2026-12-14)
- **원문 URL**: https://go.dev/blog/llm-era
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. AI가 바꾼 Go 오픈소스 현황 (최근 3개월 전년 동기 대비)
- 전체 CL(Change List, Go의 PR) 제출량이 **2배 이상 증가**했고 계속 가속화 중입니다.
- 캐주얼 기여(GitHub PR 또는 최근 6개월 내 머지된 CL이 없는 기여자)는 **3배 증가**했으나, 머지(Landing) 비율은 절반으로 떨어져 **30%**에 머물렀습니다.
- 코드 작성 비용이 낮아지면서 기여의 핵심 가치가 **무엇(what)**에서 **왜(why, 이 기여가 가치 있는가)**로 이동했습니다.

### 2. 왜 여전히 사람의 코드 리뷰가 중요한가
- 프로토타입·웹페이지·게임 같은 **바이브 코딩(Vibe-coding)** 영역은 속도가 중요하고 블랙박스 테스트만으로 충분할 수 있습니다.
- 반면 Go가 쓰이는 보안·금융·헬스케어·산업 제어 및 OS·라이브러리·컴파일러·DB 같은 **기반 소프트웨어**는 안전성과 장기 유지보수가 최우선이며, 단순성·가독성은 LLM 혼자 지킬 수 없습니다.
- 코드를 직접 작성하고 리뷰하는 과정은 엔지니어의 판단력을 기르고, Go 코드베이스 자체가 사람과 LLM 모두에게 좋은 Go 코드의 교본 역할을 합니다.

### 3. 오픈소스 사회적 계약의 균열
- 과거에는 구현 비용이 리뷰 비용보다 커서 자연스럽게 속도가 조절되었고, 버그 리포트도 실제 겪은 문제를 바탕으로 작성되었습니다.
- 직접 검토하지 않은 LLM 산출물을 메인테이너에게 그대로 떠넘기는 것은 오픈소스가 의존하는 **상호 존중**을 깨뜨리는 일입니다.

### 4. Go 프로젝트 기여자 6대 원칙 (책임은 AI가 아닌 사람에게)
1. 코드·커밋 메시지·문서·버그 리포트 제출 전 **기여자가 직접 셀프 리뷰**하고 LLM 결과물을 정리·큐레이션할 것
2. Go 프로젝트의 **기존 코딩 및 문서 스타일**을 맞출 것
3. 수정한 **모든 코드 라인과 이슈 내용을 상세히 설명**할 수 있을 것
4. **AI 도구를 공동 저자(Co-author)로 표기 금지** (책임과 CLA 서명은 사람만 가능)
5. 버그 리포트·수정은 **실제 영향 범위와 중요성**을 명확히 밝힐 것 (가설적 문제 지양)
6. CL 설명 상단에 **간결한 요약을 가급적 사람이 직접 작성**할 것 (이해 여부를 확인하는 최소한의 안전장치)

### 5. 미준수 시 조치 및 향후 계획
- 원칙에 맞지 않는 기여는 리뷰 없이 닫힐 수 있으며, 반복 위반 시 기여가 제한될 수 있습니다.
- 미완성 초안은 `"WIP"` 또는 `"unreviewed LLM draft"`로 명확히 표시하거나 질문 형태로 올리면 됩니다.
- Go 팀은 LLM에 프로젝트 기대치를 직접 안내하는 `AGENTS.md` 도입 및 기여자 자가 확인(self-attestation) 방안도 검토 중입니다(참고: Flutter, LLVM, Bytecode Alliance 정책).

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 4부작 타래 초안
- [x.md](./x.md) — X(구 트위터) 단문 + 타래 초안 (추천 첨부 4장 포함)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (3:4 세로형 · 864×1152, 6장)

> **아트 디렉션**: *Editorial Print / Monograph* (따뜻한 매트 아카이브 종이 + 얇은 `1px` 구분선 + 손그림 잉크·과슈 스타일의 공식 Go Gopher) — Nano Banana(`image-generator`)로 제작하고 전수 한글 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — LLM 시대의 Go 기여, 이제 '무엇'보다 '왜' | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_numbers.png` | 현황 데이터 — CL 2배+, 캐주얼 기여 3배, 머지율 30% | ![02_numbers](./images/02_numbers.png) |
| 03 | `images/03_why_review.png` | 바이브 코딩 vs Go 기반 소프트웨어 | ![03_why_review](./images/03_why_review.png) |
| 04 | `images/04_contract.png` | 오픈소스 사회적 계약 — 검토 없는 AI 코드와 상호 존중 | ![04_contract](./images/04_contract.png) |
| 05 | `images/05_rules.png` | Go 기여자 6대 원칙 & 책임 주체 | ![05_rules](./images/05_rules.png) |
| 06 | `images/06_outro.png` | 아웃트로 — AGENTS.md 예고 & 커뮤니티 질문 | ![06_outro](./images/06_outro.png) |
