package library

import "testing"

func TestMatchACGSigByExecutable(t *testing.T) {
	title, args, proc, hdr, ok := MatchACGSigByExecutable(`D:\Games\Wuthering Waves\Wuthering Waves Game\Client\Binaries\Win64\Client-Win64-Shipping.exe`)
	if !ok {
		t.Fatal("expected Wuthering Waves signature match")
	}
	if title != "鸣潮" || args != "-krqlv=hd" || proc != "Client-Win64-Shipping.exe" || hdr != "HDR" {
		t.Fatalf("unexpected match: title=%q args=%q proc=%q hdr=%q", title, args, proc, hdr)
	}

	title2, _, _, _, ok2 := MatchACGSigByExecutable(`D:\HoYoPlay\games\Star Rail Game\StarRail.exe`)
	if !ok2 || title2 != "崩坏：星穹铁道" {
		t.Fatalf("expected Star Rail match, got ok=%v title=%q", ok2, title2)
	}
}
