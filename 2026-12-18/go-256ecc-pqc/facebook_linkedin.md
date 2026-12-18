# Facebook & LinkedIn 포스팅 원고

- **대상 채널**:
  - Facebook 페이지: `facebook.com/gdggo`
  - LinkedIn 공식 페이지: `linkedin.com/company/gdg-golang-korea/`
  - LinkedIn 커뮤니티 그룹: `linkedin.com/groups/14515625/`
- **첨부 이미지**: `images/01_cover.png` ~ `images/07_outro.png` (전체 7장)

---

## 복붙용 본문

Go 개발자를 위한 양자내성암호(PQC) 전환 실전 가이드 (Go, 256-bit ECC, and Post-Quantum Cryptography)

2026년 12월 2일, 미국 국가안보국(NSA)이 프론티어 AI 기업들의 최신 암호 연구 공개에 따라 양자내성암호(PQC)로의 즉각적인 전환을 권고했습니다. 이에 맞춰 Go 팀(Filippo Valsorda, Neal Patel)이 2026년 12월 17일 공식 블로그를 통해 Go 생태계의 대응 현황과 실무 점검 사항을 공유했습니다.

1. 툴체인 업그레이드와 Go Checksum Database 보호
Go 팀은 2026년 12월 8일 출시된 Go 1.27.5와 Go 1.26.12로 업데이트하고, 앞으로 몇 달간 새 툴체인을 신속히 반영할 수 있도록 대비할 것을 권장합니다.
Go Checksum Database 투명성 로그에는 기존 Ed25519 서명과 더불어 새로운 ML-DSA-44 서명이 함께 기록되며, Go 1.26.12·1.27.5·1.28부터는 cmd/go가 모듈 다운로드 시 두 서명을 모두 검증합니다. 따라서 개발자 로컬 머신뿐 아니라 go.sum을 조회하거나 툴체인을 내려받는 CI 파이프라인도 반드시 함께 업데이트해야 합니다.

2. TLS 기밀성: 기본 키 셰어 전환과 CPU 오버헤드
crypto/tls는 Go 1.24부터 하이브리드 양자내성 키 교환(X25519MLKEM768)을 기본 선호해 왔습니다. 다만 go.mod 버전이 go 1.24 미만으로 고정되어 있거나 tls.Config.CurvePreferences를 직접 지정한 경우 PQ 키 교환이 비활성화될 수 있으니 점검이 필요합니다.
Go 1.26.12, 1.27.5, 1.28부터는 TLS 1.3 클라이언트가 기본적으로 X25519MLKEM768과 P-384 키 셰어만 우선 전송하고, 클라이언트·서버 모두 P-384와 P-521을 X25519·P-256보다 먼저 선호합니다(이전 동작은 GODEBUG=tlsdemote256ecc=0으로 복원 가능). 이로 인해 클라이언트 핸드셰이크 CPU 사용량이 PQ 지원 서버 기준 +26~33%, 기타 TLS 1.3 서버 +110~147%, TLS 1.2 서버 +129~175% 증가하며, Go 팀이 최적화 작업을 진행하고 있습니다.

3. GODEBUG 정책 옵션과 TLS 인증서 로드맵
보안 요구사항이 높은 환경에서는 새로운 GODEBUG 설정으로 단계적 강화를 적용할 수 있습니다.
- tlskex=no256ecc: 단독 X25519/P-256 키 교환을 차단합니다. Go 팀이 많은 환경에서 현실적인 선택지라며 지금 적용을 권장하는 옵션입니다.
- tlskex=pq: PQ 키 교환과 TLS 1.3을 강제하며, PQ 지원 서버에 대한 불필요한 P-384 키 셰어 전송 비용을 피할 수 있습니다.
- tlsauth=no256ecc / tlsauth=pq(Go 1.27+): P-256·Ed25519 인증서 서명을 거부하거나 ML-DSA 체인만 허용합니다.
한편 Chrome, Apple, Mozilla, Microsoft가 2027년 3월 15일부터 P-256 CA 신뢰 중단을 예고한 상태이며, Go 팀도 공개 신뢰 체인에 유사한 변경을 계획하면서 Merkle Tree Certificates 등 차세대 WebPKI 동향을 주시하고 있습니다. 사설 루트를 운영 중이라면 Go 1.27+에서 ML-DSA 인증서 도입을 검토해 볼 수 있습니다.

4. SSH와 FIPS 140-3 지원
- SSH(golang.org/x/crypto/ssh): v0.38.0+(Go 1.24+)부터 mlkem768x25519-sha256 키 교환을 기본 선호(OpenSSH 9.9+)하고, v0.62.0+부터는 PQ·P-384·P-521·DH 3072+를 우선합니다. 인증 측면에서는 v0.60.0+(Go 1.27+)부터 OpenSSH 10.6+ 호환 복합키 ssh-mldsa44-ed25519를 지원합니다. 호스트 키 전환 시에는 ssh.FixedHostKey 장애를 막기 위해 새 호스트 키를 먼저 배포한 뒤 HostKeyAlgorithms를 설정해야 합니다.
- FIPS 140-3: Go 1.26.12, 1.27.5, 1.28에는 CMVP 인증 #5581을 획득한 Go Cryptographic Module v1.26.0이 탑재됩니다. 기존 v1.0.0과 달리 ML-DSA를 정식 포함하므로, Go 1.28 출시 전까지는 GOFIPS140=v1.26.0을 명시적으로 지정해야 ML-DSA 옵션과 Checksum DB 이중 서명 검증을 활용할 수 있습니다.

실무에서 운영 중인 Go 서비스와 CI 환경의 암호 설정을 한 번에 점검할 수 있는 좋은 기준점입니다. 여러분의 팀에서는 이번 PQC 전환 가이드 중 어떤 항목부터 적용하실 계획인가요?

원문 읽기: https://go.dev/blog/go-256ecc-pqc

#Golang #Go언어 #GDGGolangKorea #양자내성암호 #PQC #보안 #TLS #SSH #FIPS #백엔드개발자 #개발자커뮤니티
