package designpatterns

import (
	"fmt"
	"strings"
	"time"
)

// ========== 建造者模�?(Builder Pattern) ==========
// 建造者模式将一个复杂对象的构建与它的表示分离，使得同样的构建过程可以创建不同的表示�?
// 建造者模式允许用户通过指定对象类型和内容来构建复杂对象，然后用户可以使用相同的构建过程创建不同表示的对象�?
//
// 优势�?
// 1. 封装性好：客户端不需要知道对象内部的细节
// 2. 客户端代码清晰：建造者将复杂对象的构建与表示分离
// 3. 可以逐步构建对象：可以分步骤创建对象，避免构造函数过�?
// 4. 可以改变对象的内部表示：建造者类可以独立地改变对象的内部表示
// 5. 产品构造和表示分离：建造者提供不同的构造步骤来创建不同表示的产�?
//
// 劣势�?
// 1. 增加了额外类：每个产品需要一个对应的建造�?
// 2. 复杂化代码：需要定义多个类来实现建造者模�?
// 3. 如果产品差异不大，则建造者模式可能过于复�?
// 4. 需要创建多个类：建造者、导演和产品�?
// 5. 改变产品内部结构时，可能需要修改建造者类
//
// 适用场景�?
// 1. 创建复杂对象的算法应该独立于对象的组成部分以及它们的装配方式
// 2. 构造过程必须允许构造的对象有不同的表示
// 3. 当构建复杂对象有多种可能性时
// 4. 当需要构建对象的算法应该独立于对象的组成部分以及它们的装配方式时
// 5. 当构建对象需要允许不同的内部表示�?

// ========== 不使用设计模式的劣势 ==========

// 问题：构造函数参数过多，难以理解和使�?
type ComputerBad struct {
	CPU       string
	RAM       string
	Storage   string
	GPU       string
	Monitor   string
	Keyboard  string
	Mouse     string
	OS        string
	WiFi      bool
	Bluetooth bool
	USBPorts  int
}

func NewComputerBad(cpu, ram, storage, gpu, monitor, keyboard, mouse, os string, wifi, bluetooth bool, usbPorts int) *ComputerBad {
	return &ComputerBad{
		CPU:       cpu,
		RAM:       ram,
		Storage:   storage,
		GPU:       gpu,
		Monitor:   monitor,
		Keyboard:  keyboard,
		Mouse:     mouse,
		OS:        os,
		WiFi:      wifi,
		Bluetooth: bluetooth,
		USBPorts:  usbPorts,
	}
}

// 问题：创建过程复杂，参数顺序容易出错
func CreateGamingComputerBad() *ComputerBad {
	return &ComputerBad{
		CPU:       "Intel i9",
		RAM:       "32GB DDR4",
		Storage:   "1TB SSD",
		GPU:       "RTX 4090",
		Monitor:   "27�?K显示�?,
		Keyboard:  "机械键盘",
		Mouse:     "游戏鼠标",
		OS:        "Windows 11",
		WiFi:      true,
		Bluetooth: true,
		USBPorts:  8,
	}
}

// ========== 使用设计模式的改�?==========

// 产品
type Computer struct {
	components map[string]string
	features   map[string]bool
	ports      map[string]int
}

// 建造者接�?
type ComputerBuilder interface {
	SetCPU(cpu string) ComputerBuilder
	SetRAM(ram string) ComputerBuilder
	SetStorage(storage string) ComputerBuilder
	SetGPU(gpu string) ComputerBuilder
	SetMonitor(monitor string) ComputerBuilder
	SetKeyboard(keyboard string) ComputerBuilder
	SetMouse(mouse string) ComputerBuilder
	SetOS(os string) ComputerBuilder
	EnableWiFi() ComputerBuilder
	EnableBluetooth() ComputerBuilder
	SetUSBPorts(ports int) ComputerBuilder
	Build() *Computer
}

// 具体建造�?
type GamingComputerBuilder struct {
	components map[string]string
	features   map[string]bool
	ports      map[string]int
}

func NewGamingComputerBuilder() *GamingComputerBuilder {
	return &GamingComputerBuilder{
		components: make(map[string]string),
		features:   make(map[string]bool),
		ports:      make(map[string]int),
	}
}

func (b *GamingComputerBuilder) SetCPU(cpu string) ComputerBuilder {
	b.components["CPU"] = cpu
	return b
}

func (b *GamingComputerBuilder) SetRAM(ram string) ComputerBuilder {
	b.components["RAM"] = ram
	return b
}

func (b *GamingComputerBuilder) SetStorage(storage string) ComputerBuilder {
	b.components["Storage"] = storage
	return b
}

func (b *GamingComputerBuilder) SetGPU(gpu string) ComputerBuilder {
	b.components["GPU"] = gpu
	return b
}

func (b *GamingComputerBuilder) SetMonitor(monitor string) ComputerBuilder {
	b.components["Monitor"] = monitor
	return b
}

func (b *GamingComputerBuilder) SetKeyboard(keyboard string) ComputerBuilder {
	b.components["Keyboard"] = keyboard
	return b
}

func (b *GamingComputerBuilder) SetMouse(mouse string) ComputerBuilder {
	b.components["Mouse"] = mouse
	return b
}

func (b *GamingComputerBuilder) SetOS(os string) ComputerBuilder {
	b.components["OS"] = os
	return b
}

func (b *GamingComputerBuilder) EnableWiFi() ComputerBuilder {
	b.features["WiFi"] = true
	return b
}

func (b *GamingComputerBuilder) EnableBluetooth() ComputerBuilder {
	b.features["Bluetooth"] = true
	return b
}

func (b *GamingComputerBuilder) SetUSBPorts(ports int) ComputerBuilder {
	b.ports["USB"] = ports
	return b
}

func (b *GamingComputerBuilder) Build() *Computer {
	return &Computer{
		components: b.components,
		features:   b.features,
		ports:      b.ports,
	}
}

// 办公电脑建造�?
type OfficeComputerBuilder struct {
	components map[string]string
	features   map[string]bool
	ports      map[string]int
}

func NewOfficeComputerBuilder() *OfficeComputerBuilder {
	return &OfficeComputerBuilder{
		components: make(map[string]string),
		features:   make(map[string]bool),
		ports:      make(map[string]int),
	}
}

func (b *OfficeComputerBuilder) SetCPU(cpu string) ComputerBuilder {
	b.components["CPU"] = cpu
	return b
}

func (b *OfficeComputerBuilder) SetRAM(ram string) ComputerBuilder {
	b.components["RAM"] = ram
	return b
}

func (b *OfficeComputerBuilder) SetStorage(storage string) ComputerBuilder {
	b.components["Storage"] = storage
	return b
}

func (b *OfficeComputerBuilder) SetGPU(gpu string) ComputerBuilder {
	b.components["GPU"] = gpu
	return b
}

func (b *OfficeComputerBuilder) SetMonitor(monitor string) ComputerBuilder {
	b.components["Monitor"] = monitor
	return b
}

func (b *OfficeComputerBuilder) SetKeyboard(keyboard string) ComputerBuilder {
	b.components["Keyboard"] = keyboard
	return b
}

func (b *OfficeComputerBuilder) SetMouse(mouse string) ComputerBuilder {
	b.components["Mouse"] = mouse
	return b
}

func (b *OfficeComputerBuilder) SetOS(os string) ComputerBuilder {
	b.components["OS"] = os
	return b
}

func (b *OfficeComputerBuilder) EnableWiFi() ComputerBuilder {
	b.features["WiFi"] = true
	return b
}

func (b *OfficeComputerBuilder) EnableBluetooth() ComputerBuilder {
	b.features["Bluetooth"] = false
	return b
}

func (b *OfficeComputerBuilder) SetUSBPorts(ports int) ComputerBuilder {
	b.ports["USB"] = ports
	return b
}

func (b *OfficeComputerBuilder) Build() *Computer {
	return &Computer{
		components: b.components,
		features:   b.features,
		ports:      b.ports,
	}
}

// 主管
type Director struct {
	builder ComputerBuilder
}

func NewDirector(builder ComputerBuilder) *Director {
	return &Director{builder: builder}
}

func (d *Director) SetBuilder(builder ComputerBuilder) {
	d.builder = builder
}

func (d *Director) ConstructGamingComputer() *Computer {
	return d.builder.
		SetCPU("Intel i9-13900K").
		SetRAM("32GB DDR5").
		SetStorage("2TB NVMe SSD").
		SetGPU("RTX 4080").
		SetMonitor("32�?K 144Hz显示�?).
		SetKeyboard("RGB机械键盘").
		SetMouse("游戏鼠标").
		SetOS("Windows 11 Pro").
		EnableWiFi().
		EnableBluetooth().
		SetUSBPorts(10).
		Build()
}

func (d *Director) ConstructOfficeComputer() *Computer {
	return d.builder.
		SetCPU("Intel i5-13500").
		SetRAM("16GB DDR4").
		SetStorage("512GB SSD").
		SetGPU("集成显卡").
		SetMonitor("24�?080p显示�?).
		SetKeyboard("薄膜键盘").
		SetMouse("普通鼠�?).
		SetOS("Windows 11").
		EnableWiFi().
		SetUSBPorts(6).
		Build()
}

func (d *Director) ConstructBasicComputer() *Computer {
	return d.builder.
		SetCPU("Intel i3-13100").
		SetRAM("8GB DDR4").
		SetStorage("256GB SSD").
		SetOS("Windows 11").
		SetUSBPorts(4).
		Build()
}

// 产品方法
func (c *Computer) GetSpecs() string {
	var specs []string

	for component, value := range c.components {
		specs = append(specs, fmt.Sprintf("%s: %s", component, value))
	}

	for feature, enabled := range c.features {
		if enabled {
			specs = append(specs, fmt.Sprintf("%s: 启用", feature))
		}
	}

	for port, count := range c.ports {
		specs = append(specs, fmt.Sprintf("%s端口: %d�?, port, count))
	}

	return strings.Join(specs, ", ")
}

func (c *Computer) PrintSpecs() {
	fmt.Println("电脑配置:")
	fmt.Println(c.GetSpecs())
}

// ========== 实际应用场景 ==========

// HTTP请求构建�?
type HTTPRequest struct {
	method  string
	url     string
	headers map[string]string
	body    string
	timeout time.Duration
}

type HTTPRequestBuilder struct {
	method  string
	url     string
	headers map[string]string
	body    string
	timeout time.Duration
}

func NewHTTPRequestBuilder() *HTTPRequestBuilder {
	return &HTTPRequestBuilder{
		headers: make(map[string]string),
	}
}

func (b *HTTPRequestBuilder) SetMethod(method string) *HTTPRequestBuilder {
	b.method = method
	return b
}

func (b *HTTPRequestBuilder) SetURL(url string) *HTTPRequestBuilder {
	b.url = url
	return b
}

func (b *HTTPRequestBuilder) AddHeader(key, value string) *HTTPRequestBuilder {
	b.headers[key] = value
	return b
}

func (b *HTTPRequestBuilder) SetBody(body string) *HTTPRequestBuilder {
	b.body = body
	return b
}

func (b *HTTPRequestBuilder) SetTimeout(timeout time.Duration) *HTTPRequestBuilder {
	b.timeout = timeout
	return b
}

func (b *HTTPRequestBuilder) Build() *HTTPRequest {
	return &HTTPRequest{
		method:  b.method,
		url:     b.url,
		headers: b.headers,
		body:    b.body,
		timeout: b.timeout,
	}
}

func (r *HTTPRequest) Execute() {
	fmt.Printf("发送HTTP请求: %s %s\n", r.method, r.url)
	if r.body != "" {
		fmt.Printf("请求�? %s\n", r.body)
	}
	fmt.Printf("超时设置: %v\n", r.timeout)
	for key, value := range r.headers {
		fmt.Printf("Header: %s = %s\n", key, value)
	}
}

// SQL查询构建�?
type SQLQuery struct {
	table      string
	fields     []string
	conditions map[string]interface{}
	orderBy    string
	limit      int
}

type SQLQueryBuilder struct {
	query *SQLQuery
}

func NewSQLQueryBuilder() *SQLQueryBuilder {
	return &SQLQueryBuilder{
		query: &SQLQuery{
			fields:     make([]string, 0),
			conditions: make(map[string]interface{}),
		},
	}
}

func (b *SQLQueryBuilder) Select(fields ...string) *SQLQueryBuilder {
	b.query.fields = append(b.query.fields, fields...)
	return b
}

func (b *SQLQueryBuilder) From(table string) *SQLQueryBuilder {
	b.query.table = table
	return b
}

func (b *SQLQueryBuilder) Where(key string, value interface{}) *SQLQueryBuilder {
	b.query.conditions[key] = value
	return b
}

func (b *SQLQueryBuilder) OrderBy(field string) *SQLQueryBuilder {
	b.query.orderBy = field
	return b
}

func (b *SQLQueryBuilder) Limit(count int) *SQLQueryBuilder {
	b.query.limit = count
	return b
}

func (b *SQLQueryBuilder) Build() *SQLQuery {
	return b.query
}

func (q *SQLQuery) ToSQL() string {
	var sql strings.Builder

	sql.WriteString("SELECT ")
	if len(q.fields) == 0 {
		sql.WriteString("*")
	} else {
		sql.WriteString(strings.Join(q.fields, ", "))
	}

	sql.WriteString(" FROM " + q.table)

	if len(q.conditions) > 0 {
		sql.WriteString(" WHERE ")
		conditions := make([]string, 0)
		for key, value := range q.conditions {
			conditions = append(conditions, fmt.Sprintf("%s = %v", key, value))
		}
		sql.WriteString(strings.Join(conditions, " AND "))
	}

	if q.orderBy != "" {
		sql.WriteString(" ORDER BY " + q.orderBy)
	}

	if q.limit > 0 {
		sql.WriteString(fmt.Sprintf(" LIMIT %d", q.limit))
	}

	return sql.String()
}

// ========== 演示函数 ==========

func demonstrateBuilderWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	// 问题1：参数过多，难以理解
	computer1 := NewComputerBad(
		"Intel i7", "16GB", "512GB SSD", "RTX 3060",
		"27寸显示器", "机械键盘", "游戏鼠标", "Windows 11",
		true, true, 8,
	)
	fmt.Printf("电脑1配置: %+v\n", computer1)

	// 问题2：容易出错，参数顺序容易搞错
	computer2 := CreateGamingComputerBad()
	fmt.Printf("游戏电脑配置: %+v\n", computer2)

	fmt.Println("问题�?)
	fmt.Println("1. 构造函数参数过多，难以理解和记�?)
	fmt.Println("2. 参数顺序容易出错")
	fmt.Println("3. 某些参数可能有依赖关系，难以验证")
	fmt.Println("4. 无法实现可选参�?)
	fmt.Println("5. 创建过程复杂，难以复�?)
}

func demonstrateBuilderWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 使用建造者模式创建游戏电�?
	gamingBuilder := NewGamingComputerBuilder()
	gamingComputer := gamingBuilder.
		SetCPU("Intel i9-13900K").
		SetRAM("64GB DDR5").
		SetStorage("2TB NVMe SSD + 4TB HDD").
		SetGPU("RTX 4090").
		SetMonitor("32�?K 165Hz显示�?).
		SetKeyboard("RGB机械键盘").
		SetMouse("游戏鼠标").
		SetOS("Windows 11 Pro").
		EnableWiFi().
		EnableBluetooth().
		SetUSBPorts(12).
		Build()

	fmt.Println("游戏电脑配置:")
	gamingComputer.PrintSpecs()

	// 使用主管创建标准配置
	director := NewDirector(NewGamingComputerBuilder())

	fmt.Println("\n办公电脑配置:")
	officeComputer := director.ConstructOfficeComputer()
	officeComputer.PrintSpecs()

	fmt.Println("\n基础电脑配置:")
	basicComputer := director.ConstructBasicComputer()
	basicComputer.PrintSpecs()

	// HTTP请求构建器示�?
	fmt.Println("\nHTTP请求构建器示�?")
	requestBuilder := NewHTTPRequestBuilder()
	request := requestBuilder.
		SetMethod("POST").
		SetURL("https://api.example.com/users").
		AddHeader("Content-Type", "application/json").
		AddHeader("Authorization", "Bearer token123").
		SetBody(`{"name": "张三", "email": "zhangsan@example.com"}`).
		SetTimeout(30 * time.Second).
		Build()

	request.Execute()

	// SQL查询构建器示�?
	fmt.Println("\nSQL查询构建器示�?")
	queryBuilder := NewSQLQueryBuilder()
	query := queryBuilder.
		Select("id", "name", "email").
		From("users").
		Where("status", "active").
		Where("age >", 18).
		OrderBy("created_at").
		Limit(10).
		Build()

	fmt.Printf("生成的SQL: %s\n", query.ToSQL())
}

// 这个文件演示了构建器模式的使�?
// 运行此文件：go run builder.go

