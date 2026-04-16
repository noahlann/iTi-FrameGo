package social

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type alipayMiniAppPhoneConnector struct{}

type alipayMiniAppExtra struct {
	PrivateKeyPEM     string `json:"privateKeyPem"`
	KeyVersion        string `json:"keyVersion"`
	CustomerBelongsTo string `json:"customerBelongsTo"`
}

func (c *alipayMiniAppPhoneConnector) Key() string { return consts.SocialProviderAlipayMiniPhone }

func (c *alipayMiniAppPhoneConnector) Capabilities() CapabilitySet {
	return CapabilitySet{ExchangeCode: true, FetchPhone: true}
}

func (c *alipayMiniAppPhoneConnector) Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error) {
	if cfg == nil {
		return nil, fmt.Errorf("alipay miniapp config missing")
	}
	var extra alipayMiniAppExtra
	if cfg.Extra != "" {
		if err := json.Unmarshal([]byte(cfg.Extra), &extra); err != nil {
			return nil, fmt.Errorf("decode alipay extra config: %w", err)
		}
	}
	if cfg.APIBaseURL == "" || cfg.ClientID == "" || cfg.AppID == "" || in.Code == "" || extra.PrivateKeyPEM == "" || extra.CustomerBelongsTo == "" {
		return nil, fmt.Errorf("alipay miniapp config incomplete")
	}
	restfulPath := "/v2/authorizations/applyTokenAndInquiryUserInfo"
	endpoint := strings.TrimRight(cfg.APIBaseURL, "/") + restfulPath
	requestTime := time.Now().Format("2006-01-02T15:04:05.000Z07:00")
	bodyMap := map[string]any{
		"appId":             cfg.AppID,
		"authClientId":      cfg.ClientID,
		"userInquiryType":   "AUTHORIZATION_CODE",
		"customerBelongsTo": extra.CustomerBelongsTo,
		"authCode":          in.Code,
	}
	bodyBytes, err := json.Marshal(bodyMap)
	if err != nil {
		return nil, err
	}
	signature, err := alipaySign(restfulPath, cfg.ClientID, requestTime, bodyBytes, extra.PrivateKeyPEM)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Client-Id", cfg.ClientID)
	req.Header.Set("Request-Time", requestTime)
	req.Header.Set("Signature", fmt.Sprintf("algorithm=RSA256, keyVersion=%s, signature=%s", firstNonEmpty(extra.KeyVersion, "1"), url.QueryEscape(signature)))
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var response struct {
		Result struct {
			ResultCode    string `json:"resultCode"`
			ResultStatus  string `json:"resultStatus"`
			ResultMessage string `json:"resultMessage"`
		} `json:"result"`
		UserInfo struct {
			UserID       string `json:"userId"`
			NickName     string `json:"nickName"`
			Avatar       string `json:"avatar"`
			LoginIdInfos []struct {
				LoginID     string `json:"loginId"`
				LoginIDType string `json:"loginIdType"`
			} `json:"loginIdInfos"`
			ContactInfos []struct {
				ContactNo   string `json:"contactNo"`
				ContactType string `json:"contactType"`
			} `json:"contactInfos"`
			ExtendInfo string `json:"extendInfo"`
		} `json:"userInfo"`
	}
	if err := decodeJSON(resp, &response); err != nil {
		return nil, err
	}
	if response.Result.ResultStatus != "S" {
		return nil, fmt.Errorf("alipay miniapp inquiry failed: %s", response.Result.ResultMessage)
	}
	phone := ""
	for _, info := range response.UserInfo.LoginIdInfos {
		if info.LoginIDType == "MOBILE_PHONE" && info.LoginID != "" {
			phone = info.LoginID
			break
		}
	}
	if phone == "" {
		for _, info := range response.UserInfo.ContactInfos {
			if info.ContactType == "MOBILE_PHONE" && info.ContactNo != "" {
				phone = info.ContactNo
				break
			}
		}
	}
	if phone == "" {
		return nil, fmt.Errorf("alipay miniapp phone missing")
	}
	subject := response.UserInfo.UserID
	if subject == "" {
		subject = "phone:" + phone
	}
	return &Result{
		Principal: &SocialPrincipal{
			ProviderKey:  consts.SocialProviderAlipayMiniPhone,
			ProviderType: consts.ProviderTypeMiniApp,
			AppID:        cfg.AppID,
			Subject:      subject,
		},
		Profile: &SocialProfile{
			Nickname: response.UserInfo.NickName,
			Avatar:   response.UserInfo.Avatar,
			Raw: map[string]any{
				"extendInfo": response.UserInfo.ExtendInfo,
			},
		},
		Claims: &VerifiedClaims{
			Phone:         phone,
			PhoneVerified: true,
			Source:        consts.SocialProviderAlipayMiniPhone,
			Extra: map[string]any{
				"userId": response.UserInfo.UserID,
			},
		},
	}, nil
}

func alipaySign(restfulPath, clientID, requestTime string, body []byte, privateKeyPEM string) (string, error) {
	content := fmt.Sprintf("POST /api/open%s\n%s.%s.%s", restfulPath, clientID, requestTime, string(body))
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return "", fmt.Errorf("decode alipay private key failed")
	}
	var parsedKey any
	var err error
	if parsedKey, err = x509.ParsePKCS8PrivateKey(block.Bytes); err != nil {
		parsedKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return "", err
		}
	}
	rsaKey, ok := parsedKey.(*rsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("alipay private key is not rsa")
	}
	sum := sha256.Sum256([]byte(content))
	signature, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}
