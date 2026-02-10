package designpatterns

import (
	"fmt"
)

// ========== 责任链模式 (Chain of Responsibility Pattern) ==========
// 责任链模式是一种行为设计模式，它为请求创建了一条接收者对象的链。通常，每个接收者都包含对另一个接收者的引用。如果一个对象不能处理该请求，那么它会把相同的请求传给下一个接收者，依此类推。
// 优势：
// 1. 降低耦合度：请求发送者和接收者之间没有直接耦合
// 2. 增强灵活性：可以动态地增加或删除处理者
// 3. 简化对象：客户端不需要知道处理链的结构
// 4. 职责分离：每个处理者负责自己的逻辑
// 5. 易于扩展：可以轻松添加新的处理者
//
// 劣势：
// 1. 请求可能不被处理：如果所有处理者都不能处理请求，请求可能丢失
// 2. 调试困难：请求可能经过多个处理者，调试困难
// 3. 性能影响：请求可能需要遍历整个链才能被处理
// 4. 职责不清：处理者之间的职责可能不够清晰
//
// 适用场景：
// 1. 有多个对象可以处理同一个请求，具体由哪个对象处理则在运行时动态确定
// 2. 可以在不明确指定接收者的情况下，向多个对象中的一个提交请求
// 3. 可以动态地指定处理一个请求的对象集合
// 4. 当需要请求的发送者和接收者解耦时
// 5. 当需要处理不同类型的请求时
// ========== 不使用设计模式的劣势 ==========

// 问题1：条件链难以维护 - 添加新条件需要修改现有代码
func ProcessRequestBad(requestType string, data interface{}) {
	if requestType == "authentication" {
		fmt.Println("执行身份验证...")
		// 处理身份验证逻辑
	} else if requestType == "authorization" {
		fmt.Println("执行权限验证...")
		// 处理权限验证逻辑
	} else if requestType == "validation" {
		fmt.Println("执行数据验证...")
		// 处理数据验证逻辑
	} else if requestType == "logging" {
		fmt.Println("执行日志记录...")
		// 处理日志记录逻辑
	} else {
		fmt.Println("未知请求类型")
	}
}

// 问题2：处理器耦合 - 处理逻辑与调用者紧耦合
type BadProcessor struct{}

func (p *BadProcessor) Process(requestType string, data interface{}) {
	if requestType == "authentication" {
		fmt.Println("执行身份验证...")
	} else if requestType == "authorization" {
		fmt.Println("执行权限验证...")
	} else {
		fmt.Println("未知请求类型")
	}
}

func UseBadProcessor() {
	processor := &BadProcessor{}
	processor.Process("authentication", nil)
	processor.Process("authorization", nil)
	processor.Process("unknown", nil)
}

// ========== 使用设计模式的改进 ==========

// 1. 请求处理程序接口
type Handler interface {
	SetNext(handler Handler) Handler
	Handle(request Request) bool
}

// 2. 请求结构
type Request struct {
	Type      string
	Data      interface{}
	Processed bool
}

// 3. 基础处理者
type BaseHandler struct {
	nextHandler Handler
}

func (h *BaseHandler) SetNext(handler Handler) Handler {
	h.nextHandler = handler
	return handler
}

func (h *BaseHandler) Handle(request Request) bool {
	if h.nextHandler != nil {
		return h.nextHandler.Handle(request)
	}
	return false
}

// 4. 具体处理者 - 身份验证
type AuthenticationHandler struct {
	BaseHandler
}

func (h *AuthenticationHandler) Handle(request Request) bool {
	if request.Type == "authentication" {
		fmt.Println("执行身份验证...")
		request.Processed = true
		return true
	}
	return h.BaseHandler.Handle(request)
}

// 5. 具体处理者 - 权限验证
type AuthorizationHandler struct {
	BaseHandler
}

func (h *AuthorizationHandler) Handle(request Request) bool {
	if request.Type == "authorization" {
		fmt.Println("执行权限验证...")
		request.Processed = true
		return true
	}
	return h.BaseHandler.Handle(request)
}

// 6. 具体处理者 - 数据验证
type ValidationHandler struct {
	BaseHandler
}

func (h *ValidationHandler) Handle(request Request) bool {
	if request.Type == "validation" {
		fmt.Println("执行数据验证...")
		request.Processed = true
		return true
	}
	return h.BaseHandler.Handle(request)
}

// 7. 具体处理者 - 日志记录
type LoggingHandler struct {
	BaseHandler
}

func (h *LoggingHandler) Handle(request Request) bool {
	if request.Type == "logging" {
		fmt.Println("执行日志记录...")
		request.Processed = true
		return true
	}
	return h.BaseHandler.Handle(request)
}

// 8. 高级处理者 - 错误处理
type ErrorHandler struct {
	BaseHandler
}

func (h *ErrorHandler) Handle(request Request) bool {
	if request.Processed {
		return h.BaseHandler.Handle(request)
	}

	fmt.Printf("未处理的请求类型: %s\n", request.Type)
	return false
}

// 9. 日志处理器示例
type LogHandler struct {
	logs []string
}

func (h *LogHandler) SetNext(handler Handler) Handler {
	// 创建包装处理器，保持责任链
	return &LoggingWrapperHandler{
		logs: h.logs,
		next: handler,
	}
}

func (h *LogHandler) Handle(request Request) bool {
	// 这个方法不应该被直接调用
	return false
}

type LoggingWrapperHandler struct {
	logs []string
	next Handler
}

func (w *LoggingWrapperHandler) SetNext(handler Handler) Handler {
	w.next = handler
	return handler
}

func (w *LoggingWrapperHandler) Handle(request Request) bool {
	// 记录请求
	w.logs = append(w.logs, fmt.Sprintf("请求类型: %s, 处理时间: %v", request.Type, request.Processed))

	fmt.Println("请求已记录到日志")

	// 传递给下一个处理器
	if w.next != nil {
		return w.next.Handle(request)
	}

	return false
}

// 10. 使用责任链的示例
func SetupChain() Handler {
	authHandler := &AuthenticationHandler{}
	authzHandler := &AuthorizationHandler{}
	validationHandler := &ValidationHandler{}
	loggingHandler := &LoggingHandler{}

	// 设置处理者
	authHandler.SetNext(authzHandler)
	authzHandler.SetNext(validationHandler)
	validationHandler.SetNext(loggingHandler)

	return authHandler
}

// ========== 演示函数 ==========

// 演示条件链的问题
func DemoChainBadImplementation() {
	fmt.Println("\n==== 不使用责任链模式的问题 ====")

	fmt.Println("1. 条件链难以维护")
	ProcessRequestBad("authentication", nil)
	ProcessRequestBad("authorization", nil)
	ProcessRequestBad("unknown", nil)

	fmt.Println("\n2. 处理器耦合:")
	UseBadProcessor()
}

// 演示责任链模式
func DemoChainOfResponsibility() {
	fmt.Println("\n==== 责任链模式演示 ====")

	chain := SetupChain()

	// 创建请求
	requests := []Request{
		{Type: "authentication"},
		{Type: "authorization"},
		{Type: "validation"},
		{Type: "logging"},
		{Type: "unknown"},
	}

	// 处理每个请求
	for i, request := range requests {
		fmt.Printf("\n处理请求 %d:\n", i+1)
		chain.Handle(request)
	}
}

// 演示使用日志的责任链
func DemoChainWithLogging() {
	fmt.Println("\n==== 带日志的责任链演示 ====")

	logs := []string{}
	logHandler := &LogHandler{logs: logs}

	// 创建处理链并添加日志处理
	authHandler := &AuthenticationHandler{}
	authzHandler := &AuthorizationHandler{}

	authHandler.SetNext(authzHandler)
	authzHandler.SetNext(logHandler)

	// 处理请求
	request := Request{Type: "authentication"}
	authHandler.Handle(request)

	// 查看日志
	fmt.Println("\n请求日志:")
	for i, log := range logs {
		fmt.Printf("%d. %s\n", i+1, log)
	}
}

// 演示错误处理
func DemoErrorHandling() {
	fmt.Println("\n==== 错误处理演示 ====")

	chain := SetupChain()
	errorHandler := &ErrorHandler{}
	chain.SetNext(errorHandler)

	request := Request{Type: "unknown"}
	chain.Handle(request)
}

// 演示动态修改处理链
func DemoDynamicChain() {
	fmt.Println("\n==== 动态修改处理链演示 ====")

	authHandler := &AuthenticationHandler{}
	authzHandler := &AuthorizationHandler{}

	// 初始链只有两个处理器
	authHandler.SetNext(authzHandler)

	// 处理请求
	fmt.Println("初始链处理请求")
	request := Request{Type: "authentication"}
	authHandler.Handle(request)

	// 添加新处理器
	fmt.Println("\n添加验证处理者")
	validationHandler := &ValidationHandler{}
	authzHandler.SetNext(validationHandler)

	// 处理请求
	request = Request{Type: "validation"}
	authHandler.Handle(request)
}

// 主演示函数
func DemoChainOfResponsibilityPattern() {
	fmt.Println("========== 责任链模式演示 ==========")

	DemoChainBadImplementation()
	DemoChainOfResponsibility()
	DemoChainWithLogging()
	DemoErrorHandling()
	DemoDynamicChain()

	fmt.Println("\n========== 责任链模式优点总结 ==========")
	fmt.Println("1. 解耦请求发送者和接收者")
	fmt.Println("2. 简化代码，移除条件判断")
	fmt.Println("3. 增强灵活性，可动态组合处理链")
	fmt.Println("4. 增强可扩展性，添加新处理器无需修改现有代码")
	fmt.Println("5. 单一职责，每个处理器只负责一种处理逻辑")
}
