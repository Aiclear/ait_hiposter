package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type Result struct {
	StatusCode   int      `json:"statusCode"`
	HttpStatus   string   `json:"httpStatus"`
	BodyContent  string   `json:"bodyContent"`
	ErrorContent string   `json:"errorContent"`
	ContentType  string   `json:"contentType"`
	Headers      []Header `json:"headers"`
}

type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type RequestItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Method      string   `json:"method"`
	URL         string   `json:"url"`
	Body        string   `json:"body"`
	ContentType string   `json:"contentType"`
	Headers     []Header `json:"headers"`
	Params      []Param  `json:"params"`
	FolderID    string   `json:"folderId"`
}

type Param struct {
	ID    int    `json:"id"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Folder struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	ExecutionMode  string           `json:"executionMode"`
	ParallelCount  int              `json:"parallelCount"`
	RequestIDs     []string         `json:"requestIds"`
	Requests       []RequestItem    `json:"requests,omitempty"`
	CreatedAt      string           `json:"createdAt"`
	UpdatedAt      string           `json:"updatedAt"`
}

type ExecutionConfig struct {
	Mode          string `json:"mode"`
	ParallelCount int    `json:"parallelCount"`
}

type ExecutionResult struct {
	RequestID    string  `json:"requestId"`
	RequestName  string  `json:"requestName"`
	URL          string  `json:"url"`
	Method       string  `json:"method"`
	StatusCode   int     `json:"statusCode"`
	HttpStatus   string  `json:"httpStatus"`
	ContentType  string  `json:"contentType"`
	Headers      []Header `json:"headers"`
	BodyContent  string  `json:"bodyContent"`
	ErrorContent string  `json:"errorContent"`
	DurationMs   int64   `json:"durationMs"`
	Success      bool    `json:"success"`
	ExecutedAt   string  `json:"executedAt"`
}

type BatchExecutionResult struct {
	FolderID      string            `json:"folderId"`
	FolderName    string            `json:"folderName"`
	TotalRequests int               `json:"totalRequests"`
	SuccessCount  int               `json:"successCount"`
	FailureCount  int               `json:"failureCount"`
	TotalDuration int64             `json:"totalDurationMs"`
	Results       []ExecutionResult `json:"results"`
	ExecutedAt    string            `json:"executedAt"`
}

type DataStore struct {
	Folders  []Folder      `json:"folders"`
	Requests []RequestItem `json:"requests"`
}

var dataStore DataStore
var storeMutex sync.RWMutex

func getStorePath() string {
	exePath, err := os.Executable()
	if err != nil {
		return "./hiposter_data.json"
	}
	exeDir := filepath.Dir(exePath)
	return filepath.Join(exeDir, "hiposter_data.json")
}

func loadDataStore() error {
	storeMutex.Lock()
	defer storeMutex.Unlock()

	storePath := getStorePath()
	data, err := os.ReadFile(storePath)
	if err != nil {
		if os.IsNotExist(err) {
			dataStore = DataStore{
				Folders:  []Folder{},
				Requests: []RequestItem{},
			}
			return nil
		}
		return err
	}

	return json.Unmarshal(data, &dataStore)
}

func saveDataStore() error {
	storeMutex.Lock()
	defer storeMutex.Unlock()

	storePath := getStorePath()
	data, err := json.MarshalIndent(dataStore, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(storePath, data, 0644)
}

func (a *App) Run(method string, url string, body string, contentType string, headers []Header) (Result, error) {
	var err error
	var result Result
	req, err := http.NewRequest(method, url, bytes.NewReader([]byte(body)))
	if err != nil {
		return result, fmt.Errorf("NewRequest failed: %v", err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", "hiposter/0.0.9")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Connection", "keep-alive")
	for _, h := range headers {
		if strings.TrimSpace(h.Key) != "" {
			req.Header.Set(h.Key, h.Value)
		}
	}
	cli := http.Client{}
	response, err := cli.Do(req)
	if err != nil {
		return result, fmt.Errorf("hiposter: %v", err)
	}
	defer response.Body.Close()

	result.StatusCode = response.StatusCode
	result.HttpStatus = response.Status
	result.ContentType = response.Header.Get("Content-Type")
	result.Headers = parseResponseHeaders(&response.Header)
	buf, err := io.ReadAll(response.Body)
	if err != nil {
		return result, fmt.Errorf("read body error: %v", err)
	}
	result.BodyContent = string(buf)
	return result, nil
}

func parseResponseHeaders(data *http.Header) []Header {
	var result []Header
	for k, v := range *data {
		h := Header{}
		h.Key = k
		h.Value = strings.Join(v, "")
		result = append(result, h)
	}
	return result
}

func (a *App) CreateFolder(name string) (Folder, error) {
	if err := loadDataStore(); err != nil {
		return Folder{}, err
	}

	folder := Folder{
		ID:            uuid.New().String(),
		Name:          name,
		ExecutionMode: "sequential",
		ParallelCount: 5,
		RequestIDs:    []string{},
		CreatedAt:     time.Now().Format(time.RFC3339),
		UpdatedAt:     time.Now().Format(time.RFC3339),
	}

	dataStore.Folders = append(dataStore.Folders, folder)

	if err := saveDataStore(); err != nil {
		return Folder{}, err
	}

	return folder, nil
}

func (a *App) UpdateFolder(id string, name string, executionMode string, parallelCount int) (Folder, error) {
	if err := loadDataStore(); err != nil {
		return Folder{}, err
	}

	var updatedFolder Folder
	for i, f := range dataStore.Folders {
		if f.ID == id {
			if name != "" {
				dataStore.Folders[i].Name = name
			}
			if executionMode != "" {
				dataStore.Folders[i].ExecutionMode = executionMode
			}
			if parallelCount > 0 {
				dataStore.Folders[i].ParallelCount = parallelCount
			}
			dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
			updatedFolder = dataStore.Folders[i]
			break
		}
	}

	if updatedFolder.ID == "" {
		return Folder{}, fmt.Errorf("folder not found")
	}

	if err := saveDataStore(); err != nil {
		return Folder{}, err
	}

	updatedFolder.Requests = a.getRequestsByIDs(updatedFolder.RequestIDs)

	return updatedFolder, nil
}

func (a *App) DeleteFolder(id string) error {
	if err := loadDataStore(); err != nil {
		return err
	}

	var folderToDelete *Folder
	for i, f := range dataStore.Folders {
		if f.ID == id {
			folderToDelete = &dataStore.Folders[i]
			dataStore.Folders = append(dataStore.Folders[:i], dataStore.Folders[i+1:]...)
			break
		}
	}

	if folderToDelete != nil {
		requestIdsToRemove := make(map[string]bool)
		for _, rid := range folderToDelete.RequestIDs {
			requestIdsToRemove[rid] = true
		}

		remainingRequests := []RequestItem{}
		for _, req := range dataStore.Requests {
			if !requestIdsToRemove[req.ID] {
				remainingRequests = append(remainingRequests, req)
			}
		}
		dataStore.Requests = remainingRequests
	}

	return saveDataStore()
}

func (a *App) GetFolders() ([]Folder, error) {
	if err := loadDataStore(); err != nil {
		return nil, err
	}

	result := make([]Folder, len(dataStore.Folders))
	for i, f := range dataStore.Folders {
		result[i] = f
		result[i].Requests = a.getRequestsByIDs(f.RequestIDs)
	}

	return result, nil
}

func (a *App) getRequestsByIDs(ids []string) []RequestItem {
	requests := []RequestItem{}
	for _, id := range ids {
		for _, req := range dataStore.Requests {
			if req.ID == id {
				requests = append(requests, req)
			}
		}
	}
	return requests
}

func (a *App) GetFolderByID(id string) (Folder, error) {
	if err := loadDataStore(); err != nil {
		return Folder{}, err
	}

	for _, f := range dataStore.Folders {
		if f.ID == id {
			f.Requests = a.getRequestsByIDs(f.RequestIDs)
			return f, nil
		}
	}

	return Folder{}, fmt.Errorf("folder not found")
}

func (a *App) CreateRequest(folderID string, name string, method string, url string, body string, contentType string, headers []Header, params []Param) (RequestItem, error) {
	if err := loadDataStore(); err != nil {
		return RequestItem{}, err
	}

	var folderExists bool
	for _, f := range dataStore.Folders {
		if f.ID == folderID {
			folderExists = true
			break
		}
	}

	if !folderExists {
		return RequestItem{}, fmt.Errorf("folder not found")
	}

	request := RequestItem{
		ID:          uuid.New().String(),
		Name:        name,
		Method:      method,
		URL:         url,
		Body:        body,
		ContentType: contentType,
		Headers:     headers,
		Params:      params,
		FolderID:    folderID,
	}

	dataStore.Requests = append(dataStore.Requests, request)

	for i, f := range dataStore.Folders {
		if f.ID == folderID {
			dataStore.Folders[i].RequestIDs = append(dataStore.Folders[i].RequestIDs, request.ID)
			dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}

	if err := saveDataStore(); err != nil {
		return RequestItem{}, err
	}

	return request, nil
}

func (a *App) UpdateRequest(id string, name string, method string, url string, body string, contentType string, headers []Header, params []Param) (RequestItem, error) {
	if err := loadDataStore(); err != nil {
		return RequestItem{}, err
	}

	var updatedRequest RequestItem
	for i, req := range dataStore.Requests {
		if req.ID == id {
			if name != "" {
				dataStore.Requests[i].Name = name
			}
			if method != "" {
				dataStore.Requests[i].Method = method
			}
			if url != "" {
				dataStore.Requests[i].URL = url
			}
			if body != "" {
				dataStore.Requests[i].Body = body
			}
			if contentType != "" {
				dataStore.Requests[i].ContentType = contentType
			}
			if headers != nil {
				dataStore.Requests[i].Headers = headers
			}
			if params != nil {
				dataStore.Requests[i].Params = params
			}
			updatedRequest = dataStore.Requests[i]
			break
		}
	}

	if updatedRequest.ID == "" {
		return RequestItem{}, fmt.Errorf("request not found")
	}

	for i, f := range dataStore.Folders {
		if f.ID == updatedRequest.FolderID {
			dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}

	if err := saveDataStore(); err != nil {
		return RequestItem{}, err
	}

	return updatedRequest, nil
}

func (a *App) DeleteRequest(id string) error {
	if err := loadDataStore(); err != nil {
		return err
	}

	var requestToDelete *RequestItem
	for i, req := range dataStore.Requests {
		if req.ID == id {
			requestToDelete = &dataStore.Requests[i]
			dataStore.Requests = append(dataStore.Requests[:i], dataStore.Requests[i+1:]...)
			break
		}
	}

	if requestToDelete != nil {
		for i, f := range dataStore.Folders {
			if f.ID == requestToDelete.FolderID {
				newRequestIDs := []string{}
				for _, rid := range f.RequestIDs {
					if rid != id {
						newRequestIDs = append(newRequestIDs, rid)
					}
				}
				dataStore.Folders[i].RequestIDs = newRequestIDs
				dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
				break
			}
		}
	}

	return saveDataStore()
}

func (a *App) MoveRequest(requestID string, targetFolderID string) error {
	if err := loadDataStore(); err != nil {
		return err
	}

	var request *RequestItem
	for i, req := range dataStore.Requests {
		if req.ID == requestID {
			request = &dataStore.Requests[i]
			break
		}
	}

	if request == nil {
		return fmt.Errorf("request not found")
	}

	oldFolderID := request.FolderID

	for i, f := range dataStore.Folders {
		if f.ID == oldFolderID {
			newRequestIDs := []string{}
			for _, rid := range f.RequestIDs {
				if rid != requestID {
					newRequestIDs = append(newRequestIDs, rid)
				}
			}
			dataStore.Folders[i].RequestIDs = newRequestIDs
			dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
		}
		if f.ID == targetFolderID {
			dataStore.Folders[i].RequestIDs = append(dataStore.Folders[i].RequestIDs, requestID)
			dataStore.Folders[i].UpdatedAt = time.Now().Format(time.RFC3339)
		}
	}

	for i, req := range dataStore.Requests {
		if req.ID == requestID {
			dataStore.Requests[i].FolderID = targetFolderID
			break
		}
	}

	return saveDataStore()
}

func (a *App) ExecuteRequest(requestID string) (ExecutionResult, error) {
	if err := loadDataStore(); err != nil {
		return ExecutionResult{}, err
	}

	var request *RequestItem
	for i, req := range dataStore.Requests {
		if req.ID == requestID {
			request = &dataStore.Requests[i]
			break
		}
	}

	if request == nil {
		return ExecutionResult{}, fmt.Errorf("request not found")
	}

	fullURL := request.URL
	if len(request.Params) > 0 {
		queryString := ""
		for _, p := range request.Params {
			if p.Key != "" {
				if queryString == "" {
					queryString += "?" + p.Key + "=" + p.Value
				} else {
					queryString += "&" + p.Key + "=" + p.Value
				}
			}
		}
		if queryString != "" {
			fullURL = strings.Split(fullURL, "?")[0] + queryString
		}
	}

	start := time.Now()
	result, err := a.Run(request.Method, fullURL, request.Body, request.ContentType, request.Headers)
	duration := time.Since(start).Milliseconds()

	execResult := ExecutionResult{
		RequestID:    request.ID,
		RequestName:  request.Name,
		URL:          fullURL,
		Method:       request.Method,
		StatusCode:   result.StatusCode,
		HttpStatus:   result.HttpStatus,
		ContentType:  result.ContentType,
		Headers:      result.Headers,
		BodyContent:  result.BodyContent,
		ErrorContent: result.ErrorContent,
		DurationMs:   duration,
		Success:      err == nil && result.StatusCode >= 200 && result.StatusCode < 300,
		ExecutedAt:   time.Now().Format(time.RFC3339),
	}

	if err != nil {
		execResult.ErrorContent = err.Error()
		execResult.Success = false
	}

	return execResult, nil
}

func (a *App) ExecuteFolder(folderID string) (BatchExecutionResult, error) {
	if err := loadDataStore(); err != nil {
		return BatchExecutionResult{}, err
	}

	var folder *Folder
	for i, f := range dataStore.Folders {
		if f.ID == folderID {
			folder = &dataStore.Folders[i]
			break
		}
	}

	if folder == nil {
		return BatchExecutionResult{}, fmt.Errorf("folder not found")
	}

	requests := a.getRequestsByIDs(folder.RequestIDs)

	if len(requests) == 0 {
		return BatchExecutionResult{
			FolderID:      folder.ID,
			FolderName:    folder.Name,
			TotalRequests: 0,
			SuccessCount:  0,
			FailureCount:  0,
			TotalDuration: 0,
			Results:       []ExecutionResult{},
			ExecutedAt:    time.Now().Format(time.RFC3339),
		}, nil
	}

	var results []ExecutionResult
	startTime := time.Now()

	if folder.ExecutionMode == "parallel" {
		results, _ = a.executeParallel(requests, folder.ParallelCount)
	} else {
		results, _ = a.executeSequential(requests)
	}

	actualTotalDuration := time.Since(startTime).Milliseconds()

	successCount := 0
	failureCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		} else {
			failureCount++
		}
	}

	batchResult := BatchExecutionResult{
		FolderID:      folder.ID,
		FolderName:    folder.Name,
		TotalRequests: len(requests),
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		TotalDuration: actualTotalDuration,
		Results:       results,
		ExecutedAt:    time.Now().Format(time.RFC3339),
	}

	return batchResult, nil
}

func (a *App) executeSequential(requests []RequestItem) ([]ExecutionResult, int64) {
	var results []ExecutionResult
	var totalDuration int64

	for _, req := range requests {
		execResult, err := a.ExecuteRequest(req.ID)
		if err != nil {
			execResult = ExecutionResult{
				RequestID:    req.ID,
				RequestName:  req.Name,
				URL:          req.URL,
				Method:       req.Method,
				ErrorContent: err.Error(),
				Success:      false,
				ExecutedAt:   time.Now().Format(time.RFC3339),
			}
		}
		results = append(results, execResult)
		totalDuration += execResult.DurationMs
	}

	return results, totalDuration
}

func (a *App) executeParallel(requests []RequestItem, parallelCount int) ([]ExecutionResult, int64) {
	if parallelCount <= 0 {
		parallelCount = 5
	}

	var wg sync.WaitGroup
	var resultsMutex sync.Mutex
	var results []ExecutionResult
	var totalDuration int64

	semaphore := make(chan struct{}, parallelCount)

	for _, req := range requests {
		wg.Add(1)
		go func(request RequestItem) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			execResult, err := a.ExecuteRequest(request.ID)
			if err != nil {
				execResult = ExecutionResult{
					RequestID:    request.ID,
					RequestName:  request.Name,
					URL:          request.URL,
					Method:       request.Method,
					ErrorContent: err.Error(),
					Success:      false,
					ExecutedAt:   time.Now().Format(time.RFC3339),
				}
			}

			resultsMutex.Lock()
			results = append(results, execResult)
			totalDuration += execResult.DurationMs
			resultsMutex.Unlock()
		}(req)
	}

	wg.Wait()

	return results, totalDuration
}
