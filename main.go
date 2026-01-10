package main

import (
	"bytes"
	"fmt"
	"time"

	"github.com/plasticgaming99/plastex-soundboard/sounds"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
	hook "github.com/robotn/gohook"
)

func main() {
	op := &oto.NewContextOptions{}
	op.SampleRate = 48000
	op.ChannelCount = 2
	op.Format = oto.FormatSignedInt16LE

	otoCtx, readyChan, _ := oto.NewContext(op)
	<-readyChan

	hook.Register(hook.KeyDown, []string{"num1"}, func(_ hook.Event) {
		fmt.Println("num1")
		br := bytes.NewReader(sounds.Num1)
		dc, _ := mp3.NewDecoder(br)
		p := otoCtx.NewPlayer(dc)
		p.Play()
		for p.IsPlaying() {
			time.Sleep(10 * time.Millisecond)
		}
	})
	hook.Register(hook.KeyDown, []string{"num2"}, func(_ hook.Event) {
		fmt.Println("num2")
		br := bytes.NewReader(sounds.Num2)
		dc, _ := mp3.NewDecoder(br)
		p := otoCtx.NewPlayer(dc)
		p.Play()
		for p.IsPlaying() {
			time.Sleep(10 * time.Millisecond)
		}
	})
	hook.Register(hook.KeyDown, []string{"num3"}, func(_ hook.Event) { fmt.Println("num3") })
	hook.Register(hook.KeyDown, []string{"num4"}, func(_ hook.Event) { fmt.Println("num4") })
	hook.Register(hook.KeyDown, []string{"num5"}, func(_ hook.Event) { fmt.Println("num5") })
	hook.Register(hook.KeyDown, []string{"num6"}, func(_ hook.Event) { fmt.Println("num6") })
	hook.Register(hook.KeyDown, []string{"num7"}, func(_ hook.Event) { fmt.Println("num7") })
	hook.Register(hook.KeyDown, []string{"num8"}, func(_ hook.Event) { fmt.Println("num8") })
	hook.Register(hook.KeyDown, []string{"num9"}, func(_ hook.Event) { fmt.Println("num9") })
	hook.Register(hook.KeyDown, []string{"num0"}, func(_ hook.Event) { fmt.Println("num0") })
	hook.Register(hook.KeyDown, []string{"num_minus"}, func(_ hook.Event) { fmt.Println("num_minus") })
	hook.Register(hook.KeyDown, []string{"num_plus"}, func(_ hook.Event) { fmt.Println("num_plus") })
	hook.Register(hook.KeyDown, []string{"num_asterisk"}, func(_ hook.Event) { fmt.Println("num_asterisk") })
	hook.Register(hook.KeyDown, []string{"num_slash"}, func(_ hook.Event) { fmt.Println("num_slash") })
	s := hook.Start()
	<-hook.Process(s)
}
