package designpatterns

import (
	"fmt"
	"strings"
	"time"
)

// ========== 装饰器模�?(Decorator Pattern) ==========
// 装饰器模式动态地给一个对象添加一些额外的职责�?// 就增加功能来说，装饰器模式比生成子类更为灵活。装饰器模式提供了一�?即插即用"的方式来扩展对象的功能�?//
// 优势�?// 1. 遵循开闭原则：可以在不修改现有对象的情况下添加新功�?// 2. 提供了一种灵活的职责扩展方式：比继承更灵�?// 3. 可以组合多个装饰器：可以实现多重装饰
// 4. 避免在层次结构顶层的类中有过多的特征：避免类爆炸
// 5. 简化了代码：不必为每个具体功能创建子类
//
// 劣势�?// 1. 增加了系统的复杂性：需要创建多个装饰器�?// 2. 调试困难：多层装饰器可能会使调试变得困难
// 3. 创建顺序很重要：装饰器的顺序会影响功�?// 4. 可能会产生许多小对象：多个装饰器可能导致许多小对�?// 5. 与其他模式结合可能会增加复杂性：与组合模式结合可能会使代码更复杂
//
// 适用场景�?// 1. 在不影响其他对象的情况下，以动态、透明的方式给单个对象添加职责
// 2. 当想要用子类来扩展功能不实际的时�?// 3. 当需要处理功能组合时
// 4. 当希望避免在层次结构顶部的类中有许多特征�?// 5. 当需要运行时添加或删除功能时

// ========== 不使用设计模式的劣势 ==========

// 问题：功能扩展需要修改原有类，违反开闭原�?type CoffeeBad struct {
	name  string
	price float64
}

func (c *CoffeeBad) GetDescription() string {
	return c.name
}

func (c *CoffeeBad) GetCost() float64 {
	return c.price
}

// 如果需要添加牛奶、巧克力等功能，需要修改CoffeeBad�?type CoffeeWithMilkBad struct {
	coffee *CoffeeBad
}

func (c *CoffeeWithMilkBad) GetDescription() string {
	return c.coffee.GetDescription() + " + 牛奶"
}

func (c *CoffeeWithMilkBad) GetCost() float64 {
	return c.coffee.GetCost() + 2.0
}

// 每增加一种配料都要创建新的类，类爆炸
type CoffeeWithMilkAndSugarBad struct {
	coffee *CoffeeBad
}

func (c *CoffeeWithMilkAndSugarBad) GetDescription() string {
	return c.coffee.GetDescription() + " + 牛奶 + �?
}

func (c *CoffeeWithMilkAndSugarBad) GetCost() float64 {
	return c.coffee.GetCost() + 2.0 + 0.5
}

// ========== 使用设计模式的改�?==========

// 组件接口：定义咖啡的基本操作
type Coffee interface {
	GetDescription() string
	GetCost() float64
}

// 具体组件：基础咖啡
type BaseCoffee struct {
	name  string
	price float64
}

func NewBaseCoffee() *BaseCoffee {
	return &BaseCoffee{
		name:  "黑咖�?,
		price: 10.0,
	}
}

func (c *BaseCoffee) GetDescription() string {
	return c.name
}

func (c *BaseCoffee) GetCost() float64 {
	return c.price
}

// 装饰器基�?type CoffeeDecorator struct {
	coffee Coffee
}

func (d *CoffeeDecorator) GetDescription() string {
	return d.coffee.GetDescription()
}

func (d *CoffeeDecorator) GetCost() float64 {
	return d.coffee.GetCost()
}

// 具体装饰器：牛奶
type MilkDecorator struct {
	*CoffeeDecorator
}

func NewMilkDecorator(coffee Coffee) *MilkDecorator {
	return &MilkDecorator{
		CoffeeDecorator: &CoffeeDecorator{coffee: coffee},
	}
}

func (d *MilkDecorator) GetDescription() string {
	return d.coffee.GetDescription() + " + 牛奶"
}

func (d *MilkDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 2.0
}

// 具体装饰器：�?type SugarDecorator struct {
	*CoffeeDecorator
}

func NewSugarDecorator(coffee Coffee) *SugarDecorator {
	return &SugarDecorator{
		CoffeeDecorator: &CoffeeDecorator{coffee: coffee},
	}
}

func (d *SugarDecorator) GetDescription() string {
	return d.coffee.GetDescription() + " + �?
}

func (d *SugarDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 0.5
}

// 具体装饰器：巧克�?type ChocolateDecorator struct {
	*CoffeeDecorator
}

func NewChocolateDecorator(coffee Coffee) *ChocolateDecorator {
	return &ChocolateDecorator{
		CoffeeDecorator: &CoffeeDecorator{coffee: coffee},
	}
}

func (d *ChocolateDecorator) GetDescription() string {
	return d.coffee.GetDescription() + " + 巧克�?
}

func (d *ChocolateDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 3.0
}

// 具体装饰器：香草
type VanillaDecorator struct {
	*CoffeeDecorator
}

func NewVanillaDecorator(coffee Coffee) *VanillaDecorator {
	return &VanillaDecorator{
		CoffeeDecorator: &CoffeeDecorator{coffee: coffee},
	}
}

func (d *VanillaDecorator) GetDescription() string {
	return d.coffee.GetDescription() + " + 香草"
}

func (d *VanillaDecorator) GetCost() float64 {
	return d.coffee.GetCost() + 1.5
}

// ========== 实际应用场景 ==========

// 文本处理系统
type TextProcessor interface {
	Process(text string) string
}

type BaseTextProcessor struct{}

func (p *BaseTextProcessor) Process(text string) string {
	return text
}

// 装饰器：转换为大�?type UpperCaseDecorator struct {
	processor TextProcessor
}

func NewUpperCaseDecorator(processor TextProcessor) *UpperCaseDecorator {
	return &UpperCaseDecorator{processor: processor}
}

func (d *UpperCaseDecorator) Process(text string) string {
	return strings.ToUpper(d.processor.Process(text))
}

// 装饰器：添加前缀
type PrefixDecorator struct {
	processor TextProcessor
	prefix    string
}

func NewPrefixDecorator(processor TextProcessor, prefix string) *PrefixDecorator {
	return &PrefixDecorator{
		processor: processor,
		prefix:    prefix,
	}
}

func (d *PrefixDecorator) Process(text string) string {
	return d.prefix + d.processor.Process(text)
}

// 装饰器：添加后缀
type SuffixDecorator struct {
	processor TextProcessor
	suffix    string
}

func NewSuffixDecorator(processor TextProcessor, suffix string) *SuffixDecorator {
	return &SuffixDecorator{
		processor: processor,
		suffix:    suffix,
	}
}

func (d *SuffixDecorator) Process(text string) string {
	return d.processor.Process(text) + d.suffix
}

// 装饰器：去除空格
type TrimDecorator struct {
	processor TextProcessor
}

func NewTrimDecorator(processor TextProcessor) *TrimDecorator {
	return &TrimDecorator{processor: processor}
}

func (d *TrimDecorator) Process(text string) string {
	return strings.TrimSpace(d.processor.Process(text))
}

// 装饰器：日志记录
type LogDecorator struct {
	processor TextProcessor
	startTime time.Time
}

func NewLogDecorator(processor TextProcessor) *LogDecorator {
	return &LogDecorator{
		processor: processor,
		startTime: time.Now(),
	}
}

func (d *LogDecorator) Process(text string) string {
	fmt.Printf("开始处理文�? %s\n", text)
	result := d.processor.Process(text)
	fmt.Printf("处理完成，耗时: %v\n", time.Since(d.startTime))
	return result
}

// HTTP请求装饰�?type HTTPRequestDecorator interface {
	Execute() error
}

type BaseHTTPRequest struct {
	url    string
	method string
}

func NewBaseHTTPRequest(url, method string) *BaseHTTPRequest {
	return &BaseHTTPRequest{
		url:    url,
		method: method,
	}
}

func (r *BaseHTTPRequest) Execute() error {
	fmt.Printf("发送HTTP请求: %s %s\n", r.method, r.url)
	return nil
}

// 装饰器：添加认证
type AuthDecorator struct {
	request HTTPRequestDecorator
	token   string
}

func NewAuthDecorator(request HTTPRequestDecorator, token string) *AuthDecorator {
	return &AuthDecorator{
		request: request,
		token:   token,
	}
}

func (d *AuthDecorator) Execute() error {
	fmt.Printf("添加认证�? Authorization: Bearer %s\n", d.token)
	return d.request.Execute()
}

// 装饰器：添加重试机制
type RetryDecorator struct {
	request    HTTPRequestDecorator
	maxRetries int
}

func NewRetryDecorator(request HTTPRequestDecorator, maxRetries int) *RetryDecorator {
	return &RetryDecorator{
		request:    request,
		maxRetries: maxRetries,
	}
}

func (d *RetryDecorator) Execute() error {
	for i := 0; i < d.maxRetries; i++ {
		fmt.Printf("尝试执行请求 (�?d�?\n", i+1)
		err := d.request.Execute()
		if err == nil {
			return nil
		}
		fmt.Printf("请求失败，重试中...\n")
	}
	return fmt.Errorf("请求失败，已重试%d�?, d.maxRetries)
}

// 装饰器：缓存响应
type CacheDecorator struct {
	request HTTPRequestDecorator
	cache   map[string]bool
}

func NewCacheDecorator(request HTTPRequestDecorator) *CacheDecorator {
	return &CacheDecorator{
		request: request,
		cache:   make(map[string]bool),
	}
}

func (d *CacheDecorator) Execute() error {
	cacheKey := fmt.Sprintf("%s_%s", d.request.(*BaseHTTPRequest).method, d.request.(*BaseHTTPRequest).url)

	if d.cache[cacheKey] {
		fmt.Println("从缓存返回响�?)
		return nil
	}

	err := d.request.Execute()
	if err == nil {
		d.cache[cacheKey] = true
		fmt.Println("响应已缓�?)
	}
	return err
}

// 数据验证装饰�?type DataValidator interface {
	Validate(data interface{}) error
}

type BaseValidator struct{}

func (v *BaseValidator) Validate(data interface{}) error {
	fmt.Printf("基础验证: %v\n", data)
	return nil
}

type RangeValidator struct {
	validator DataValidator
	min       float64
	max       float64
}

func NewRangeValidator(validator DataValidator, min, max float64) *RangeValidator {
	return &RangeValidator{
		validator: validator,
		min:       min,
		max:       max,
	}
}

func (v *RangeValidator) Validate(data interface{}) error {
	if num, ok := data.(float64); ok {
		if num < v.min || num > v.max {
			return fmt.Errorf("数�?%f 不在范围�?[%f, %f]", num, v.min, v.max)
		}
	}
	return v.validator.Validate(data)
}

type RequiredValidator struct {
	validator DataValidator
	required  bool
}

func NewRequiredValidator(validator DataValidator, required bool) *RequiredValidator {
	return &RequiredValidator{
		validator: validator,
		required:  required,
	}
}

func (v *RequiredValidator) Validate(data interface{}) error {
	if v.required && data == nil {
		return fmt.Errorf("数据不能为空")
	}
	return v.validator.Validate(data)
}

// ========== 辅助函数 ==========

func PrintCoffeeOrder(coffee Coffee) {
	fmt.Printf("订单: %s - ¥%.2f\n", coffee.GetDescription(), coffee.GetCost())
}

func PrintTextProcessing(processor TextProcessor, text string) {
	result := processor.Process(text)
	fmt.Printf("处理结果: %s\n", result)
}

func PrintValidation(validator DataValidator, data interface{}) {
	err := validator.Validate(data)
	if err != nil {
		fmt.Printf("验证失败: %v\n", err)
	} else {
		fmt.Println("验证通过")
	}
}

// ========== 演示函数 ==========

func demonstrateDecoratorWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	// 基础咖啡
	coffee := &CoffeeBad{name: "黑咖�?, price: 10.0}
	fmt.Printf("基础咖啡: %s - ¥%.2f\n", coffee.GetDescription(), coffee.GetCost())

	// 添加牛奶的咖�?	coffeeWithMilk := &CoffeeWithMilkBad{coffee: coffee}
	fmt.Printf("牛奶咖啡: %s - ¥%.2f\n", coffeeWithMilk.GetDescription(), coffeeWithMilk.GetCost())

	// 添加牛奶和糖的咖�?	coffeeWithMilkAndSugar := &CoffeeWithMilkAndSugarBad{coffee: coffee}
	fmt.Printf("牛奶糖咖�? %s - ¥%.2f\n", coffeeWithMilkAndSugar.GetDescription(), coffeeWithMilkAndSugar.GetCost())

	fmt.Println("问题�?)
	fmt.Println("1. 类爆炸：每种配料组合都需要一个新�?)
	fmt.Println("2. 违反开闭原则：无法在不修改现有类的情况下添加新功能")
	fmt.Println("3. 代码重复：大量相似的装饰器类")
	fmt.Println("4. 难以维护：复杂的继承层次结构")
	fmt.Println("5. 静态组合：编译时就确定了功能组�?)
}

func demonstrateDecoratorWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 咖啡订单系统
	fmt.Println("1. 咖啡订单系统:")

	baseCoffee := NewBaseCoffee()
	PrintCoffeeOrder(baseCoffee)

	// 添加牛奶
	coffeeWithMilk := NewMilkDecorator(baseCoffee)
	PrintCoffeeOrder(coffeeWithMilk)

	// 添加牛奶和糖
	coffeeWithMilkAndSugar := NewMilkDecorator(NewSugarDecorator(baseCoffee))
	PrintCoffeeOrder(coffeeWithMilkAndSugar)

	// 添加多种配料
	deluxeCoffee := NewChocolateDecorator(
		NewVanillaDecorator(
			NewMilkDecorator(
				NewSugarDecorator(baseCoffee),
			),
		),
	)
	PrintCoffeeOrder(deluxeCoffee)

	// 文本处理系统
	fmt.Println("\n2. 文本处理系统:")

	baseProcessor := &BaseTextProcessor{}

	// 基本文本处理
	PrintTextProcessing(baseProcessor, "hello world")

	// 转换为大�?	upperProcessor := NewUpperCaseDecorator(baseProcessor)
	PrintTextProcessing(upperProcessor, "hello world")

	// 添加前缀和后缀
	prefixProcessor := NewPrefixDecorator(upperProcessor, "[处理后] ")
	suffixProcessor := NewSuffixDecorator(prefixProcessor, " [完毕]")
	PrintTextProcessing(suffixProcessor, "hello world")

	// 去除空格处理
	trimProcessor := NewTrimDecorator(suffixProcessor)
	PrintTextProcessing(trimProcessor, "  hello world  ")

	// 添加日志记录
	logProcessor := NewLogDecorator(trimProcessor)
	PrintTextProcessing(logProcessor, "hello world")

	// HTTP请求装饰�?	fmt.Println("\n3. HTTP请求装饰�?")

	baseRequest := NewBaseHTTPRequest("https://api.example.com/data", "GET")

	// 添加认证
	authRequest := NewAuthDecorator(baseRequest, "abc123token")

	// 添加重试机制
	retryRequest := NewRetryDecorator(authRequest, 3)

	// 添加缓存
	cacheRequest := NewCacheDecorator(retryRequest)

	err := cacheRequest.Execute()
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
	}

	// 数据验证装饰�?	fmt.Println("\n4. 数据验证装饰�?")

	baseValidator := &BaseValidator{}

	// 添加必填验证
	requiredValidator := NewRequiredValidator(baseValidator, true)
	PrintValidation(requiredValidator, nil)
	PrintValidation(requiredValidator, "数据")

	// 添加范围验证
	rangeValidator := NewRangeValidator(requiredValidator, 0, 100)
	PrintValidation(rangeValidator, 50)
	PrintValidation(rangeValidator, 150)
	PrintValidation(rangeValidator, nil)
}

