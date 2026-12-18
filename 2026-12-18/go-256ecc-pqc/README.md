# 2026-12-18 · Go, 양자내성암호(PQC) 전환 실전 가이드 (Go, 256-bit ECC, and Post-Quantum Cryptography)

## 메타데이터

- **정리일**: 2026-12-18
- **원문 제목**: Go, 256-bit ECC, and Post-Quantum Cryptography
- **원문 작성**: Filippo Valsorda (Geomys) and Neal Patel (Google) (2026-12-17)
- **원문 URL**: https://go.dev/blog/go-256ecc-pqc
- **배포 대상 채널**: Instagram (`@golang.korea`), Threads (`@golang.korea`), X (`@GolangKorea`), Facebook (`facebook.com/gdggo`), LinkedIn (`company/gdg-golang-korea`, `groups/14515625`)

---

## 핵심 요약

### 1. 왜 지금인가? NSA 권고와 Go 긴급 업데이트
- **2026년 12월 2일**, 미국 NSA가 프론티어 AI 기업들의 최신 암호 연구 공개에 따라 양자내성암호(PQC)로의 즉각적인 전환을 권고했습니다.
- Go 팀은 **2026년 12월 8일** 출시된 **Go 1.27.5**와 **Go 1.26.12**로의 즉시 업데이트를 권장하며, 향후 몇 달간 새 툴체인을 신속히 반영할 수 있도록 준비해 달라고 안내했습니다.

### 2. Go Checksum Database 공급망 보호
- Go Checksum Database의 투명성 로그에 기존 **Ed25519** 서명과 함께 새로운 **ML-DSA-44** 서명이 추가되었습니다.
- **Go 1.26.12, Go 1.27.5, Go 1.28**부터 `cmd/go`가 모듈 다운로드 시 두 서명을 모두 검증하므로, 로컬 개발 환경은 물론 `go.sum`이나 툴체인을 내려받는 **CI 환경**도 함께 업그레이드해야 합니다.

### 3. TLS 기밀성: 기본 키 셰어 변화와 CPU 비용
- `crypto/tls`는 Go 1.24부터 하이브리드 양자내성 키 교환(`X25519MLKEM768`)을 기본 지원해 왔습니다. 단, `tls.Config.CurvePreferences`를 수동 지정하거나 `go.mod` 버전이 `go 1.24` 미만이면 비활성화될 수 있어 확인이 필요합니다.
- **Go 1.26.12, 1.27.5, 1.28**부터 TLS 1.3 클라이언트는 기본적으로 `X25519MLKEM768`과 `P-384` 키 셰어만 우선 전송하며, 모든 클라이언트와 TLS 1.3 서버는 `P-384`, `P-521`을 `X25519`, `P-256`보다 우선 선호합니다(`tlsdemote256ecc=0`으로 이전 동작 복구 가능).
- 클라이언트 측 핸드셰이크 CPU 사용량은 PQ 지원 서버 **+26~33%**, 기타 TLS 1.3 서버 **+110~147%**, TLS 1.2 서버 **+129~175%** 증가하며 Go 팀이 최적화를 진행 중입니다.

### 4. TLS 정책(`GODEBUG`)과 인증서 로드맵
- `tlskex=no256ecc`: 단독 `X25519`/`P-256` 키 교환만 차단하며, Go 팀은 가능한 환경에서 **지금 바로 적용**할 것을 권장합니다.
- `tlskex=pq`: PQ 키 교환과 TLS 1.3을 강제하며, PQ 지원 서버 접속 시 선제적 `P-384` 전송으로 인한 CPU 오버헤드도 줄일 수 있습니다.
- Chrome, Apple, Mozilla, Microsoft가 **2027년 3월 15일**부터 `P-256` CA 신뢰 중단을 예고함에 따라 Go 역시 유사한 변경과 **Merkle Tree Certificates** 동향을 주시하고 있습니다.
- 사설 루트 인증서 환경에서는 **ML-DSA 인증서(Go 1.27+)**나 `P-384`/`P-521`/RSA 인증서를 사용할 수 있으며, `tlsauth=no256ecc` 또는 `tlsauth=pq`(Go 1.27+)로 정책을 강제할 수 있습니다.

### 5. SSH 양자내성 전환 (`golang.org/x/crypto/ssh`)
- **기밀성**: `v0.38.0+`(Go 1.24+ 빌드)부터 `mlkem768x25519-sha256` 키 교환을 기본 선호(OpenSSH 9.9+ 호환)하며, `v0.62.0+`부터는 PQ, `P-384`, `P-521`, 3072+ bit DH를 우선합니다. `ssh.KeyExchangeMLKEM768X25519`만 허용해 강제할 수도 있습니다.
- **인증**: `v0.60.0+`(Go 1.27+ 빌드)부터 OpenSSH 10.6+ 호환 복합키 `ssh-mldsa44-ed25519`를 지원합니다. 호스트 키 마이그레이션 시에는 **새 호스트 키를 클라이언트에 먼저 배포**한 뒤 `ssh.ClientConfig.HostKeyAlgorithms`를 설정해야 `ssh.FixedHostKey` 장애를 피할 수 있습니다.

### 6. FIPS 140-3 준수 (`Go Cryptographic Module v1.26.0`)
- Go 1.26.12, 1.27.5, 1.28에는 **CMVP 인증 #5581**을 받은 최종 검증 모듈 **Go Cryptographic Module v1.26.0**이 포함됩니다.
- 기존 `v1.0.0`에는 ML-KEM만 있고 **ML-DSA가 없어** ML-DSA 옵션, `tlsauth=pq`, Checksum DB ML-DSA 서명이 동작하지 않습니다.
- Go 1.28 출시 전까지 `GOFIPS140=certified`는 여전히 `v1.0.0`을 선택하므로, 당분간 **`GOFIPS140=v1.26.0`**을 명시적으로 지정하는 것이 권장됩니다.

---

## 채널별 포스팅 파일

- [instagram.md](./instagram.md) — 인스타그램 피드 캐러셀 캡션 + 스토리 문구
- [threads.md](./threads.md) — Threads 5부작 타래 초안
- [x.md](./x.md) — X(구 트위터) 단문 + 타래 초안 (추천 첨부 4장 포함)
- [facebook_linkedin.md](./facebook_linkedin.md) — Facebook 페이지 & LinkedIn 상세 본문

---

## 카드뉴스 이미지 세트 (4:5 세로형 · 1080×1350, 인스타 3:4 그리드 안전 여백 적용, 7장)

> **아트 디렉션**: *Architectural Blueprint / Drafting (Graph-Paper Edition)* (미색 모눈 제도판 종이 + 코발트/앰버 3색 인쇄 잉크 + `1px` 제도선과 코너 등록 마크 + 손그림 펜화·과슈 스타일의 공식 Go Gopher) — Nano Banana(`image-generator`)로 제작하고 전수 한글·기술 식별자 검수를 마쳤습니다.

| 순서 | 파일 | 슬라이드 주제 | 미리보기 |
| :---: | :--- | :--- | :--- |
| 01 | `images/01_cover.png` | 커버 — Go, 양자내성암호(PQC) 전환 실전 가이드 | ![01_cover](./images/01_cover.png) |
| 02 | `images/02_background_sumdb.png` | 배경 & Checksum DB — NSA 권고, Go 1.27.5/1.26.12, Ed25519 + ML-DSA-44 | ![02_background_sumdb](./images/02_background_sumdb.png) |
| 03 | `images/03_tls_kex.png` | TLS 기밀성 — X25519MLKEM768 + P-384 기본값 & CPU 비용 | ![03_tls_kex](./images/03_tls_kex.png) |
| 04 | `images/04_tls_auth.png` | TLS 정책 & 인증 — GODEBUG 플래그 & 2027.03.15 P-256 CA 로드맵 | ![04_tls_auth](./images/04_tls_auth.png) |
| 05 | `images/05_ssh.png` | SSH PQC — mlkem768x25519-sha256 & ssh-mldsa44-ed25519 | ![05_ssh](./images/05_ssh.png) |
| 06 | `images/06_fips.png` | FIPS 140-3 — CMVP #5581 모듈 v1.26.0 & GOFIPS140=v1.26.0 | ![06_fips](./images/06_fips.png) |
| 07 | `images/07_outro.png` | 실전 체크리스트 — 지금 점검할 4가지 & 커뮤니티 질문 | ![07_outro](./images/07_outro.png) |
