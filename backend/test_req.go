package main

import (
    "encoding/json"
    "fmt"
)

type CompareFilter struct {
    Vendor      *string `json:"vendor"`
    ServiceType string  `json:"service_type"`
}

type CompareRequest struct {
    Filters []CompareFilter `json:"filters"`
}

func main() {
    jsonStr := `[{"vendor":"alibaba","service_type":"compute"}]`
    
    var req CompareRequest
    err := json.Unmarshal([]byte(jsonStr), &req)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Printf("Filters count: %d\n", len(req.Filters))
    fmt.Printf("Filter[0].Vendor: %v, value: %s\n", req.Filters[0].Vendor != nil, *req.Filters[0].Vendor)
    fmt.Printf("Filter[0].ServiceType: '%s'\n", req.Filters[0].ServiceType)
    
    // 注意：ServiceType 默认值是 ""，不是 "compute"！
    // 因为外层是 Filters 数组，每个 filter 都有 service_type！
}
