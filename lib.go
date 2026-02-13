package binance

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/encratite/commons"
	"github.com/encratite/ohlc"
)

type TickerData24H struct {
	Symbol string `json:"symbol"`
	PriceChange string `json:"priceChange"`
	PriceChangePercent string `json:"priceChangePercent"`
	WeightedAvgPrice string `json:"weightedAvgPrice"`
	LastPrice string `json:"lastPrice"`
	LastQty string `json:"lastQty"`
	OpenPrice string `json:"openPrice"`
	HighPrice string `json:"highPrice"`
	LowPrice string `json:"lowPrice"`
	Volume string `json:"volume"`
	QuoteVolume string `json:"quoteVolume"`
	OpenTime int64 `json:"openTime"`
	CloseTime int64 `json:"closeTime"`
	FirstId int `json:"firstId"`
	LastId int `json:"lastId"`
	Count int `json:"count"`
}

func GetLastPrice(symbol string) (float64, error) {
	url := "https://www.binance.com/fapi/v1/ticker/24hr"
	parameters := map[string]string{
		"symbol": symbol,
	}
	data, err := commons.DownloadJSON[TickerData24H](url, parameters)
	if err != nil {
		return math.NaN(), fmt.Errorf("Failed to download data from Binance: %v", err)
	}
	lastPrice, err := commons.ParseFloat(data.LastPrice)
	if err != nil {
		return math.NaN(), fmt.Errorf("Failed to parse last price: %s", data.LastPrice)
	}
	return lastPrice, nil
}

func LoadRecords(symbol string, timeFrame ohlc.TimeFrame, perpetual bool) ([]ohlc.Record, error) {
	now := time.Now().UTC()
	unixMilliseconds := now.UnixMilli()
	var interval string
	switch timeFrame {
	case ohlc.TimeFrameD1:
		interval = "1d"
	case ohlc.TimeFrameH1:
		interval = "1h"
	case ohlc.TimeFrameM30:
		interval = "30m"
	case ohlc.TimeFrameM15:
		interval = "15m"
	default:
		return nil, fmt.Errorf("Unknown time frame constant")
	}
	var url string
	var parameters map[string]string
	if perpetual {
		url = "https://www.binance.com/fapi/v1/continuousKlines"
		parameters = map[string]string{
			"interval": interval,
			"limit": "1000",
			"pair": symbol,
			"contractType": "PERPETUAL",
		}
	} else {
		url = "https://www.binance.com/api/v3/uiKlines"
		parameters = map[string]string{
			"symbol": symbol,
			"interval": interval,
			"limit": "1000",
			"endTime": commons.Int64ToString(unixMilliseconds),
		}
	}
	data, err := commons.DownloadJSON[[]json.RawMessage](url, parameters)
	if err != nil {
		return nil, fmt.Errorf("Failed to download data from Binance: %v", err)
	}
	records := []ohlc.Record{}
	for _, recordData := range data {
		fields := []json.RawMessage{}
		err := json.Unmarshal(recordData, &fields)
		if err != nil {
			return nil, fmt.Errorf("Failed to unmarshal fields")
		}
		var recordUnixMilliseconds int64
		err = json.Unmarshal(fields[0], &recordUnixMilliseconds)
		if err != nil {
			return nil, fmt.Errorf("Failed to unmarshal UNIX timestamp")
		}
		timestamp := time.UnixMilli(recordUnixMilliseconds).UTC()
		unmarshalFloat := func (index int) (float64, error) {
			var floatString string
			err = json.Unmarshal(fields[index], &floatString)
			if err != nil {
				return math.NaN(), fmt.Errorf("Failed to unmarshal float")
			}
			value := commons.MustParseFloat(floatString)
			return value, nil
		}
		open, err := unmarshalFloat(1)
		if err != nil {
			return nil, err
		}
		high, err := unmarshalFloat(2)
		if err != nil {
			return nil, err
		}
		low, err := unmarshalFloat(3)
		if err != nil {
			return nil, err
		}
		close, err := unmarshalFloat(4)
		if err != nil {
			return nil, err
		}
		record := ohlc.Record{
			Timestamp: timestamp,
			Open: open,
			High: high,
			Low: low,
			Close: close,
		}
		records = append(records, record)
	}
	return records, nil
}