# Threads 타래 원고 (`@golang.korea`)

- **발행 방식**: 5개 연속 스레드(타래), 각 글에 아래 추천 카드 첨부
- **원문 링크**: 마지막 타래(5/5)에 배치

---

## [1/5] 훅 + 배경 & Checksum DB (`01_cover.png`, `02_background_sumdb.png`)

미국 NSA가 2026년 12월 2일 양자내성암호(PQC) 즉각 전환을 권고한 데 이어, Go 팀이 공식 블로그에 실전 대응 가이드를 공개했습니다.

먼저 2026년 12월 8일 출시된 Go 1.27.5와 Go 1.26.12부터는 Checksum DB 투명성 로그의 Ed25519 + ML-DSA-44 이중 서명을 모두 검증합니다.
로컬뿐만 아니라 go.sum이나 툴체인을 받는 CI 환경도 반드시 함께 업그레이드해 두어야 합니다.

---

## [2/5] TLS 1.3 기본값 변화와 CPU 비용 (`03_tls_kex.png`)

crypto/tls의 기본 동작도 한층 보수적으로 바뀌었습니다.

Go 1.26.12·1.27.5·1.28부터 TLS 1.3 클라이언트는 X25519MLKEM768과 P-384 키 셰어만 우선 전송하고, P-384·P-521을 X25519·P-256보다 우선 선호합니다.
go.mod가 go 1.24 이상인지, CurvePreferences를 수동 고정해 PQ 키 교환을 꺼두지 않았는지 점검해 보세요.

참고로 이번 변화로 클라이언트 핸드셰이크 CPU 사용량이 다소 늘었지만(PQ 서버 +26~33%, 기타 TLS 1.3 +110~147%), Go 팀이 최적화를 진행 중입니다.

---

## [3/5] GODEBUG 정책과 TLS 인증서 로드맵 (`04_tls_auth.png`)

원하는 보안 강도에 맞춰 GODEBUG 플래그도 바로 쓸 수 있습니다.

- tlskex=no256ecc: 단독 X25519/P-256 키 교환 차단 (Go 팀이 지금 적용을 권장하는 옵션)
- tlskex=pq: PQ 키 교환 + TLS 1.3 강제 (PQ 서버 대상 CPU 비용도 절감)
- tlsauth=no256ecc / tlsauth=pq: 인증서 서명 정책 강제

Chrome·Apple·Mozilla·MS가 2027년 3월 15일 P-256 CA 신뢰 중단을 예고한 만큼, 사설 루트 환경이라면 ML-DSA 인증서(Go 1.27+) 전환도 준비해 볼 시점입니다.

---

## [4/5] SSH & FIPS 140-3 업데이트 (`05_ssh.png`, `06_fips.png`)

SSH와 FIPS 환경도 함께 업데이트되었습니다.

golang.org/x/crypto/ssh는 v0.38.0+(Go 1.24+)부터 mlkem768x25519-sha256 키 교환을, v0.60.0+(Go 1.27+)부터는 OpenSSH 10.6+ 호환 복합키 ssh-mldsa44-ed25519 인증을 지원합니다.

FIPS 140-3을 사용 중이라면 CMVP #5581 검증을 마친 Go Cryptographic Module v1.26.0에 ML-DSA가 처음 포함되었으니, Go 1.28 전까지는 GOFIPS140=v1.26.0을 직접 지정하는 것을 권장합니다.

---

## [5/5] 지금 점검할 4가지 & 원문 링크 (`07_outro.png`)

당장 실행할 수 있는 체크리스트 4가지입니다.

1. 로컬·CI 툴체인을 Go 1.27.5 또는 1.26.12로 업그레이드
2. go.mod >= 1.24 및 CurvePreferences 미고정 확인
3. GODEBUG=tlskex=no256ecc 단계적 적용 테스트
4. x/crypto 최신화 및 GOFIPS140=v1.26.0 전환 검토

여러분 팀의 PQC 전환은 어디부터 시작하실 계획인가요?

원문 보기: https://go.dev/blog/go-256ecc-pqc
