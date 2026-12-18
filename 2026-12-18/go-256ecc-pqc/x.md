# X (Twitter) 포스팅 원고 (`@GolangKorea`)

- **이미지 제한**: 1개 포스트당 최대 4장
- **단문 추천 4장**: `images/01_cover.png`, `images/02_background_sumdb.png`, `images/03_tls_kex.png`, `images/07_outro.png`

---

## 옵션 A: 단문 1건 + 카드 4장 (추천)

Go 팀이 공식 블로그에 「Go, 256-bit ECC, and Post-Quantum Cryptography」를 공개했습니다.

- Go 1.27.5 · 1.26.12 업그레이드 권장 (Checksum DB에서 Ed25519 + ML-DSA-44 이중 서명 검증)
- crypto/tls 기본 키 셰어를 X25519MLKEM768 + P-384 중심으로 전환 (GODEBUG=tlskex=no256ecc 권장)
- x/crypto/ssh PQ 키 교환·복합키 인증 및 FIPS 140-3 모듈 v1.26.0(CMVP #5581) ML-DSA 지원

로컬·CI 툴체인부터 단계적으로 점검해 보세요.
https://go.dev/blog/go-256ecc-pqc

#Golang #Go언어 #PQC #양자내성암호 #GDGGolangKorea

---

## 옵션 B: 4연속 타래 (카드 7장 전체 분할 첨부)

### [1/4] 첨부: `01_cover.png`, `02_background_sumdb.png`
미국 NSA의 양자내성암호(PQC) 즉각 전환 권고에 맞춰 Go 팀이 공식 대응 가이드를 발표했습니다.
Go 1.27.5와 1.26.12부터 cmd/go는 Checksum DB의 Ed25519와 ML-DSA-44 서명을 모두 검증하므로, 로컬과 CI 환경 모두 업그레이드가 필요합니다.

### [2/4] 첨부: `03_tls_kex.png`, `04_tls_auth.png`
crypto/tls는 이제 X25519MLKEM768과 P-384 키 셰어만 우선 전송하고 P-384/P-521을 선호합니다.
go.mod가 go 1.24 이상인지, CurvePreferences가 고정돼 있지 않은지 확인하고 GODEBUG=tlskex=no256ecc 적용을 테스트해 보세요. (2027.03.15 브라우저 P-256 CA 신뢰 중단도 예고됐습니다.)

### [3/4] 첨부: `05_ssh.png`, `06_fips.png`
golang.org/x/crypto/ssh는 mlkem768x25519-sha256(v0.38.0+)과 복합 인증키 ssh-mldsa44-ed25519(v0.60.0+, Go 1.27+)를 지원합니다.
FIPS 140-3 사용자는 ML-DSA가 처음 포함된 검증 모듈(CMVP #5581)을 쓰기 위해 GOFIPS140=v1.26.0 지정을 권장합니다.

### [4/4] 첨부: `07_outro.png`
지금 점검할 4가지:
1) Go 1.27.5 또는 1.26.12 업그레이드
2) go.mod >= 1.24 및 CurvePreferences 확인
3) GODEBUG=tlskex=no256ecc 테스트
4) x/crypto 최신화 및 GOFIPS140=v1.26.0 검토

원문 보기: https://go.dev/blog/go-256ecc-pqc
#Golang #GDGGolangKorea
