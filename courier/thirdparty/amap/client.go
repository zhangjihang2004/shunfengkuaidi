package amap

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

type GeocodeResult struct {
	Lng float64
	Lat float64
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// Geocode 将地址转换为经纬度
func (c *Client) Geocode(address string) (*GeocodeResult, error) {
	u := fmt.Sprintf("https://restapi.amap.com/v3/geocode/geo?address=%s&key=%s&output=json",
		url.QueryEscape(address), c.apiKey)
	resp, err := c.httpClient.Get(u)
	if err != nil {
		return nil, fmt.Errorf("amap geocode request error: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Status   string `json:"status"`
		Geocodes []struct {
			Location string `json:"location"` // "lng,lat"
		} `json:"geocodes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("amap geocode decode error: %w", err)
	}
	if result.Status != "1" || len(result.Geocodes) == 0 {
		return nil, fmt.Errorf("amap geocode failed for address: %s", address)
	}

	var lng, lat float64
	if _, err := fmt.Sscanf(result.Geocodes[0].Location, "%f,%f", &lng, &lat); err != nil {
		return nil, fmt.Errorf("amap parse location error: %w", err)
	}
	return &GeocodeResult{Lng: lng, Lat: lat}, nil
}

// HaversineDistance 计算两点之间的球面距离（米）
func HaversineDistance(lng1, lat1, lng2, lat2 float64) float64 {
	const R = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	rlat1 := lat1 * math.Pi / 180
	rlat2 := lat2 * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rlat1)*math.Cos(rlat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
