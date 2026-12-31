//go:build darwin || windows || linux

package app

import "testing"

func TestHostedClipboardWritesHaveUnknownSequence(t *testing.T) {
	previous := hostedServices.Load()
	t.Cleanup(func() { UseHostedServices(previous) })
	var text string
	var imageBytes int
	UseHostedServices(&HostedServices{
		SetClipboardText:  func(value string) error { text = value; return nil },
		SetClipboardImage: func(png []byte) error { imageBytes = len(png); return nil },
	})
	if seq, err := SetClipboardTextWithSequence("hello"); err != nil || seq != 0 || text != "hello" {
		t.Fatalf("hosted text write = %q, seq=%d, err=%v", text, seq, err)
	}
	picture := clipboardPicturePNG(t, 2, 2)
	if seq, err := SetClipboardImageWithSequence(picture); err != nil || seq != 0 || imageBytes != len(picture) {
		t.Fatalf("hosted image write = %d bytes, seq=%d, err=%v", imageBytes, seq, err)
	}
}

func TestSetClipboardWithSequenceReturnsDriverSequence(t *testing.T) {
	driver, err := NewDriver(Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	before := ClipboardSequence()
	textSeq, err := SetClipboardTextWithSequence("hello")
	if err != nil {
		t.Fatal(err)
	}
	if textSeq == 0 || textSeq == before || textSeq != ClipboardSequence() {
		t.Fatalf("textSeq = %d (before=%d, current=%d), want new matching sequence", textSeq, before, ClipboardSequence())
	}

	if seq, err := SetClipboardTextWithSequence("bad\x00text"); err == nil || seq != 0 {
		t.Fatalf("NUL text returned seq=%d, err=%v; want 0 and error", seq, err)
	}

	picture := clipboardPicturePNG(t, 2, 2)
	imageSeq, err := SetClipboardImageWithSequence(picture)
	if err != nil {
		t.Fatal(err)
	}
	if imageSeq == 0 || imageSeq == textSeq || imageSeq != ClipboardSequence() {
		t.Fatalf("imageSeq = %d (textSeq=%d, current=%d), want new matching sequence", imageSeq, textSeq, ClipboardSequence())
	}

	if seq, err := SetClipboardImageWithSequence([]byte("not a png")); err == nil || seq != 0 {
		t.Fatalf("invalid PNG returned seq=%d, err=%v; want 0 and error", seq, err)
	}
}
