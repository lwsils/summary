package ocr

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// BaiduOCR 百度OCR实现
type BaiduOCR struct {
	APIKey      string
	SecretKey   string
	accessToken string
	tokenExpire time.Time
}

// NewBaiduOCR 创建百度OCR实例
func NewBaiduOCR(apiKey, secretKey string) *BaiduOCR {
	return &BaiduOCR{
		APIKey:    apiKey,
		SecretKey: secretKey,
	}
}

// getAccessToken 获取access_token
func (b *BaiduOCR) getAccessToken(ctx context.Context) (string, error) {
	// 如果token未过期，直接返回
	if b.accessToken != "" && time.Now().Before(b.tokenExpire) {
		return b.accessToken, nil
	}

	// 获取新token
	tokenURL := fmt.Sprintf(
		"https://aip.baidubce.com/oauth/2.0/token?grant_type=client_credentials&client_id=%s&client_secret=%s",
		b.APIKey,
		b.SecretKey,
	)

	resp, err := http.Get(tokenURL)
	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	if result.Error != "" {
		return "", fmt.Errorf("baidu api error: %s - %s", result.Error, result.ErrorDesc)
	}

	b.accessToken = result.AccessToken
	b.tokenExpire = time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)

	return b.accessToken, nil
}

// RecognizeImage 识别图片（通用文字+公式）
func (b *BaiduOCR) RecognizeImage(ctx context.Context, imagePath string) (*OCRResult, error) {
	// 读取图片并转为base64
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read image: %w", err)
	}
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	// 获取access token
	token, err := b.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	// 1. 先识别通用文字
	text, err := b.recognizeGeneralText(token, imageBase64)
	if err != nil {
		return nil, err
	}

	// 2. 识别数学公式
	formulas, err := b.recognizeFormulas(token, imageBase64)
	if err != nil {
		// 公式识别失败不影响整体流程
		formulas = []string{}
	}

	return &OCRResult{
		Text:     text,
		Formulas: formulas,
		Images:   []string{}, // TODO: 如果需要提取图形，需要额外处理
	}, nil
}

// recognizeGeneralText 识别通用文字
func (b *BaiduOCR) recognizeGeneralText(token, imageBase64 string) (string, error) {
	apiURL := "https://aip.baidubce.com/rest/2.0/ocr/v1/general_basic?access_token=" + token

	data := url.Values{}
	data.Set("image", imageBase64)

	resp, err := http.Post(apiURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to call general ocr api: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		WordsResult []struct {
			Words string `json:"words"`
		} `json:"words_result"`
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if result.ErrorCode != 0 {
		return "", fmt.Errorf("baidu ocr error: %d - %s", result.ErrorCode, result.ErrorMsg)
	}

	// 拼接识别结果
	var lines []string
	for _, item := range result.WordsResult {
		lines = append(lines, item.Words)
	}

	return strings.Join(lines, "\n"), nil
}

// recognizeFormulas 识别数学公式
func (b *BaiduOCR) recognizeFormulas(token, imageBase64 string) ([]string, error) {
	apiURL := "https://aip.baidubce.com/rest/2.0/ocr/v1/formula?access_token=" + token

	data := url.Values{}
	data.Set("image", imageBase64)

	resp, err := http.Post(apiURL, "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to call formula ocr api: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		WordsResult []struct {
			Words string `json:"words"` // LaTeX格式
		} `json:"words_result"`
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode formula response: %w", err)
	}

	if result.ErrorCode != 0 {
		return nil, fmt.Errorf("baidu formula ocr error: %d - %s", result.ErrorCode, result.ErrorMsg)
	}

	var formulas []string
	for _, item := range result.WordsResult {
		if item.Words != "" {
			formulas = append(formulas, item.Words)
		}
	}

	return formulas, nil
}

// RecognizeFormula 只识别公式
func (b *BaiduOCR) RecognizeFormula(ctx context.Context, imagePath string) ([]string, error) {
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read image: %w", err)
	}
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	token, err := b.getAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	return b.recognizeFormulas(token, imageBase64)
}

// RecognizeText 只识别文字
func (b *BaiduOCR) RecognizeText(ctx context.Context, imagePath string) (string, error) {
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to read image: %w", err)
	}
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	token, err := b.getAccessToken(ctx)
	if err != nil {
		return "", err
	}

	return b.recognizeGeneralText(token, imageBase64)
}
