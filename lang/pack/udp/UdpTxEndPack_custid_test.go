package udp

import (
	"testing"

	"github.com/whatap/golib/io"
)

func roundTripTxEnd(t *testing.T, ver int32, custid string) *UdpTxEndPack {
	t.Helper()
	p := NewUdpTxEndPackVer(ver)
	p.Host = "localhost"
	p.Uri = "/order"
	p.McallerStepId = 77
	p.Custid = custid

	out := io.NewDataOutputX()
	p.Write(out)

	got := NewUdpTxEndPackVer(ver)
	got.Read(io.NewDataInputX(out.ToByteArray()))
	return got
}

// ver20108 부터 python TX_END 끝에 Custid 가 실린다.
func TestUdpTxEndPackPythonCustid(t *testing.T) {
	got := roundTripTxEnd(t, 20108, "glb-0001")
	if got.Custid != "glb-0001" {
		t.Fatalf("Custid = %q, want %q", got.Custid, "glb-0001")
	}
	if got.McallerStepId != 77 {
		t.Fatalf("preceding field broken: McallerStepId=%d", got.McallerStepId)
	}
}

// python 에이전트가 실제로 보내는 순서: ... McallerStepId, LoginId, SessionId, TurnId, Custid.
// 앞의 세 필드에 값이 있어도 Custid 를 정확한 자리에서 읽어야 한다.
func TestUdpTxEndPackPythonCustidAfterVer20107Fields(t *testing.T) {
	p := NewUdpTxEndPackVer(20108)
	p.Host = "localhost"
	p.Uri = "/order"
	out := io.NewDataOutputX()
	p.Write(out)
	body := out.ToByteArray()

	// Write 가 쓴 꼬리(빈 필드 3개 + 빈 Custid = 2바이트 길이 x 4)를 실제 값으로 바꿔 쓴다.
	raw := io.NewDataOutputX()
	raw.WriteBytes(body[:len(body)-8])
	raw.WriteTextShortLength("user-1")
	raw.WriteTextShortLength("sess-1")
	raw.WriteTextShortLength("turn-1")
	raw.WriteTextShortLength("glb-0002")

	got := NewUdpTxEndPackVer(20108)
	got.Read(io.NewDataInputX(raw.ToByteArray()))
	if got.Custid != "glb-0002" {
		t.Fatalf("Custid = %q, want %q", got.Custid, "glb-0002")
	}
}

// 구버전 python 에이전트(ver20107 이하)는 Custid 를 보내지 않는다 - 읽지도 쓰지도 않아야 한다.
func TestUdpTxEndPackPythonCustidOldVersion(t *testing.T) {
	got := roundTripTxEnd(t, 20107, "glb-0001")
	if got.Custid != "" {
		t.Fatalf("Custid = %q, want empty for ver20107", got.Custid)
	}
	if got.McallerStepId != 77 {
		t.Fatalf("McallerStepId = %d", got.McallerStepId)
	}
}
