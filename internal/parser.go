package internal

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

var whitespaceRE = regexp.MustCompile(`\s+`)

func CleanSequence(raw, label string) string {
	s := raw
	if i := strings.Index(s, label); i >= 0 {
		s = s[i+len(label):]
	}
	return whitespaceRE.ReplaceAllString(s, "")
}

func NewChromeContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("window-size", "1920,1080"),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)

	if timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, timeout)
	}

	cancelFunc := func() {
		cancel()
		allocCancel()
	}

	return ctx, cancelFunc
}
