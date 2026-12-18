# Instagram 포스팅 원고 (`@golang.korea`)

- **첨부 이미지 (캐러셀 7장, `4:5` · `1080×1350`)**: `images/01_cover.png` ~ `images/07_outro.png`
- **업로드 팁**: 인스타 업로드 화면 좌측 하단 비율 확장 버튼(`<>`)을 눌러 `1:1` 대신 `4:5` 원본 비율로 선택해 올려주세요 (좌우 `34px` 안전 여백이 있어 `3:4` 프로필 그리드에서도 글자가 잘리지 않습니다).
- **원문 링크**: https://go.dev/blog/go-256ecc-pqc (프로필 링크 `golangkorea.github.io/social` 안내)

---

## 복붙용 피드 본문

2026년 12월 2일 미국 NSA가 최신 암호 연구 공개에 따라 양자내성암호(PQC)로의 즉각적인 전환을 권고했습니다.
이에 맞춰 Go 팀이 공식 블로그에 「Go, 256-bit ECC, and Post-Quantum Cryptography」(2026년 12월 17일)를 공개하며 Go 개발자가 지금 점검해야 할 조치를 정리했습니다.

이번 글의 핵심 내용을 7장 카드뉴스로 요약했습니다.

1. 툴체인과 모듈 공급망 업데이트
2026년 12월 8일 출시된 Go 1.27.5와 Go 1.26.12부터 Checksum DB 투명성 로그의 Ed25519 + ML-DSA-44 이중 서명을 모두 검증합니다. 로컬 개발 환경은 물론 CI 시스템까지 함께 업그레이드해 두는 것이 안전합니다.

2. TLS 1.3 기본값 변화와 CPU 비용
crypto/tls는 이제 X25519MLKEM768과 P-384 키 셰어만 우선 전송하고, P-384·P-521을 X25519·P-256보다 먼저 선호합니다.
go.mod 버전이 go 1.24 이상인지, tls.Config.CurvePreferences를 수동 고정해 PQ 키 교환을 막고 있지 않은지 꼭 확인해 주세요. (클라이언트 핸드셰이크 CPU 증가는 Go 팀이 최적화 중입니다.)

3. 단계적 GODEBUG 정책과 인증서 로드맵
- tlskex=no256ecc: 단독 X25519/P-256 키 교환 차단 (가능한 환경에 즉시 적용 권장)
- tlskex=pq: PQ 키 교환 + TLS 1.3 강제
- 2027년 3월 15일 주요 브라우저의 P-256 CA 신뢰 중단 예고에 따라, 사설 루트는 ML-DSA 인증서(Go 1.27+) 전환을 고려할 수 있습니다.

4. SSH와 FIPS 140-3 지원
golang.org/x/crypto/ssh는 mlkem768x25519-sha256(v0.38.0+)과 복합 인증키 ssh-mldsa44-ed25519(v0.60.0+, Go 1.27+)를 지원합니다.
또한 FIPS 140-3 환경이라면 Go 1.28 전까지는 GOFIPS140=v1.26.0을 직접 지정해야 ML-DSA와 새로운 검증 모듈(CMVP #5581)을 사용할 수 있습니다.

여러분의 Go 프로덕션과 CI 환경에서는 양자내성암호(PQC) 전환을 어디부터 시작하실 계획인가요? 댓글로 경험을 나눠주세요.

원문 블로그(go.dev/blog/go-256ecc-pqc)와 GDG Golang Korea 공식 채널은 프로필 링크에서 바로 확인하실 수 있습니다.

#Golang #Go언어 #GDGGolangKorea #양자내성암호 #PQC #보안 #TLS #SSH #백엔드개발자 #개발자커뮤니티

---

## Instagram 스토리 티저 문구 (링크 스티커용)

- 상단 문구: `NSA PQC 전환 권고, Go 개발자 대응 가이드`
- 하단 문구: `Go 1.27.5·1.26.12 변경점부터 TLS·SSH·FIPS까지 7장으로 정리했어요`
- 링크 스티커 URL: `https://go.dev/blog/go-256ecc-pqc`
