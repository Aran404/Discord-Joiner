package client

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/bogdanfinn/fhttp/cookiejar"
	tls_client "github.com/bogdanfinn/tls-client"
)

var (
	BlackListedOS []string = []string{"Firefox", "OPR"}
)

// Tls Client Features:
// Proxy Support
// Follow Redirects
// Cookie Jar
// Supports: Chrome, Firefox, Opera, Safari Mac, Safari Ios

// TO DO:
// Randomize Accept-Language                           []
// Randomize OS Version (Mainly MacOs)                 []
// Randomize Browser Sub Version                       [X]
// Add Mobile Support (Check if headers match pc ones) []
// Make Sure Sec-CH-UA matches                         []
// Add Discord App Tls Profile                         []

// Mac Safari does not have Sec-CH-UA
// Mobile headers might not be the same
func NewTlsClient(proxy string, followRedirects bool, timeout int) (string, map[string]interface{}, tls_client.HttpClient, error) {
	var ClientHeaders = map[string]map[string]interface{}{
		"C103": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/103.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/103.0.0.0 Safari/537.36"}),
			"Version":       "103",
			"ClientProfile": tls_client.Chrome_103,
		},
		"C104": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/104.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/104.0.0.0 Safari/537.36"}),
			"Version":       "104",
			"ClientProfile": tls_client.Chrome_104,
		},
		"C105": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/105.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/105.0.0.0 Safari/537.36"}),
			"Version":       "105",
			"ClientProfile": tls_client.Chrome_105,
		},
		"C106": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/106.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/106.0.0.0 Safari/537.36"}),
			"Version":       "106",
			"ClientProfile": tls_client.Chrome_106,
		},
		"C107": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/107.0.0.0 Safari/537.36"}),
			"Version":       "107",
			"ClientProfile": tls_client.Chrome_107,
		},
		"C108": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36"}),
			"Version":       "108",
			"ClientProfile": tls_client.Chrome_108,
		},
		"F102": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:107.0) Gecko/20100101 Firefox/102.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13.1; rv:102.0) Gecko/20100101 Firefox/102.0"}),
			"Version":       "102",
			"ClientProfile": tls_client.Firefox_102,
		},
		"F104": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:107.0) Gecko/20100101 Firefox/104.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13.1; rv:104.0) Gecko/20100101 Firefox/104.0"}),
			"Version":       "104",
			"ClientProfile": tls_client.Firefox_104,
		},
		"F105": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:107.0) Gecko/20100101 Firefox/105.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13.1; rv:105.0) Gecko/20100101 Firefox/105.0"}),
			"Version":       "105",
			"ClientProfile": tls_client.Firefox_105,
		},
		"F106": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:107.0) Gecko/20100101 Firefox/106.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13.1; rv:106.0) Gecko/20100101 Firefox/106.0"}),
			"Version":       "106",
			"ClientProfile": tls_client.Firefox_106,
		},
		"O89": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/89.0.0.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/89.0.0.0"}),
			"Version":       "89",
			"ClientProfile": tls_client.Opera_89,
		},
		"O90": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/90.0.0.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/90.0.0.0"}),
			"Version":       "90",
			"ClientProfile": tls_client.Opera_89,
		},
		"O91": {
			"UserAgent":     Random([]string{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/91.0.0.0", "Mozilla/5.0 (Macintosh; Intel Mac OS X 13_1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36 OPR/91.0.0.0"}),
			"Version":       "91",
			"ClientProfile": tls_client.Opera_91,
		},
		"S15_6_1": {
			"UserAgent":     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.6.1 Safari/605.1.15",
			"Version":       "15_6_1",
			"ClientProfile": tls_client.Safari_15_6_1,
		},
		"S16_0": {
			"UserAgent":     "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Safari/605.1.15",
			"Version":       "16_0",
			"ClientProfile": tls_client.Safari_16_0,
		},
		"S15_5": {
			"UserAgent":     "Mozilla/5.0 (iPhone; CPU iPhone OS 14_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.5 Mobile/15E148 Safari/604.1",
			"Version":       "15_5",
			"ClientProfile": tls_client.Safari_IOS_15_5,
		},
		"S15_6": {
			"UserAgent":     "Mozilla/5.0 (iPhone; CPU iPhone OS 14_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.6 Mobile/15E148 Safari/604.1",
			"Version":       "15_6",
			"ClientProfile": tls_client.Safari_IOS_15_6,
		},
		"SI16_0": {
			"UserAgent":     "Mozilla/5.0 (iPhone; CPU iPhone OS 14_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Mobile/15E148 Safari/604.1",
			"Version":       "16_0",
			"ClientProfile": tls_client.Safari_IOS_16_0,
		},
	}

	jar, err := cookiejar.New(nil)

	if err != nil {
		return "", map[string]interface{}{}, nil, fmt.Errorf("creating cookiejar: %v", err)
	}

	browser, details := MapRandom(ClientHeaders)

	options := []tls_client.HttpClientOption{
		tls_client.WithTimeout(timeout),
		tls_client.WithCookieJar(jar),
		tls_client.WithRandomTLSExtensionOrder(),
		tls_client.WithClientProfile(details["ClientProfile"].(tls_client.ClientProfile)),
		tls_client.WithInsecureSkipVerify(),
	}

	if proxy != "" {
		options = append(options, tls_client.WithProxyUrl("http://"+proxy))
	} else if !followRedirects {
		options = append(options, tls_client.WithNotFollowRedirects())
	}

	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)

	if err != nil {
		return "", map[string]interface{}{}, nil, fmt.Errorf("creating client: %v", err)
	}

	return browser, details, client, nil
}

func Random(s []string) string {
	rand.Seed(time.Now().Unix())

	rn := rand.Int() % len(s)

	return s[rn]
}

func MapRandom(mp map[string]map[string]interface{}) (k string, v map[string]interface{}) {
	rand.Seed(time.Now().Unix())

	i := rand.Intn(len(mp))
	for k := range mp {
		if i == 0 {
			return k, mp[k]
		}
		i--
	}

	panic("Past**")
}

func NotBlacklistedOS(userAgent string) bool {
	for _, v := range BlackListedOS {
		if strings.Contains(userAgent, v) {
			return false
		}
	}

	return true
}
