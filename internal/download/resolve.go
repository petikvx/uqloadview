package download

import (
	"context"
	"fmt"
	"strings"

	"uqloadview/internal/api"
)

func MediaForFile(ctx context.Context, client *api.Client, code, quality string, hls bool) (mediaURL, title string, err error) {
	if client != nil {
		infos, infoErr := client.FileInfo(ctx, code)
		if infoErr == nil && len(infos) > 0 {
			title = infos[0].FileTitle
		}
	}

	pageURL, pageErr := HLSFromPage(ctx, code, quality)
	if pageErr == nil && pageURL != "" && !isPromo(pageURL) {
		return pageURL, title, nil
	}

	if client == nil {
		if pageErr != nil {
			return "", title, pageErr
		}
		return "", title, fmt.Errorf("no media url")
	}

	link, apiErr := client.FileDirectLink(ctx, code, quality, true)
	if apiErr != nil {
		if pageErr != nil {
			return "", title, fmt.Errorf("%v; API fallback: %w", pageErr, apiErr)
		}
		return "", title, apiErr
	}
	mediaURL = link.Pick(quality, hls)
	if mediaURL == "" || isPromo(mediaURL) {
		if pageErr != nil {
			return "", title, fmt.Errorf("player HLS: %v; API only returned a promo clip (no Premium bandwidth)", pageErr)
		}
		return "", title, fmt.Errorf("API direct_link returned a promo clip; player HLS URL not found")
	}
	return mediaURL, title, nil
}

func RefererFor(code string) string {
	if strings.TrimSpace(code) == "" {
		return "https://uqload.vc/"
	}
	return PageURL(code)
}
