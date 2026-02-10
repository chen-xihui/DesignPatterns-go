package designpatterns

import (
	"fmt"
	"strings"
)

// ========== 适配器模式 (Adapter Pattern) ==========
// 适配器模式将一个类的接口转换成客户期望的另一个接口，使得原本不兼容的类能够合作
// 适配器让接口不兼容的类能够协同工作，解决了现有类与目标接口不匹配的问题
//
// 优势：
// 1. 复用现有类：不需要修改现有代码就能使它与新的接口协同工作
// 2. 解耦客户端和具体实现：客户端只与接口交互，不关心具体的实现
// 3. 增强系统的可扩展性：可以引入新的适配器而无需修改现有代码
// 4. 符合开闭原则：对扩展开放，对修改关闭
// 5. 降低了系统的耦合度：适配器将接口不匹配的类解耦
//
// 劣势：
// 1. 增加了系统的复杂性：需要额外的适配器类
// 2. 可能影响性能：适配过程可能会增加一定的开销
// 3. 可能隐藏了一些设计问题：过度依赖适配器可能掩盖了设计问题
//
// 适用场景：
// 1. 想要使用一个现有的类，而它的接口不符合需求
// 2. 想要创建一个可以复用的类，该类可以与其他不相关的类或不可预见的类协同工作
// 3. 需要转换多个现有子类到同一个接口时，适配器模式比继承更合适
// 4. 系统需要与一个提供相同功能但使用不同接口的第三方库协同工作时

// ========== 不使用设计模式的劣势 ==========

// 问题：现有接口与期望接口不匹配，需要修改现有代码
type OldPaymentSystem struct{}

func (p *OldPaymentSystem) LegacyCharge(amount float64, cardNumber string) error {
	fmt.Printf("旧系统扣费 %.2f，卡号: %s\n", amount, cardNumber)
	return nil
}

func (p *OldPaymentSystem) LegacyRefund(amount float64, transactionID string) error {
	fmt.Printf("旧系统退款 %.2f，交易ID: %s\n", amount, transactionID)
	return nil
}

// 期望的新接口
type ModernPayment interface {
	ProcessPayment(amount float64, currency string) error
	ProcessRefund(amount float64, currency string, reason string) error
	GetTransactionDetails(id string) (map[string]interface{}, error)
}

// 客户端期望使用新接口，但现有系统不支持
func ProcessPaymentWithModernInterface(payment ModernPayment, amount float64) error {
	err := payment.ProcessPayment(amount, "CNY")
	if err != nil {
		return err
	}

	details, err := payment.GetTransactionDetails("TXN123")
	if err == nil {
		fmt.Printf("交易详情: %v\n", details)
	}

	return nil
}

// ========== 使用设计模式的改进 ==========

// 适配器：将旧接口适配为新接口
type PaymentAdapter struct {
	oldSystem     *OldPaymentSystem
	transactionID string
}

func NewPaymentAdapter(oldSystem *OldPaymentSystem) *PaymentAdapter {
	return &PaymentAdapter{
		oldSystem:     oldSystem,
		transactionID: "TXN123",
	}
}

func (a *PaymentAdapter) ProcessPayment(amount float64, currency string) error {
	// 将新接口调用转换为旧接口调用
	cardNumber := "****-****-****-1234"
	err := a.oldSystem.LegacyCharge(amount, cardNumber)
	if err != nil {
		return err
	}

	// 模拟生成交易ID
	a.transactionID = fmt.Sprintf("TXN%d", int(amount*100))
	fmt.Printf("适配器：支付成功，交易ID: %s\n", a.transactionID)
	return nil
}

func (a *PaymentAdapter) ProcessRefund(amount float64, currency string, reason string) error {
	err := a.oldSystem.LegacyRefund(amount, a.transactionID)
	if err != nil {
		return err
	}

	fmt.Printf("适配器：退款成功，原因: %s\n", reason)
	return nil
}

func (a *PaymentAdapter) GetTransactionDetails(id string) (map[string]interface{}, error) {
	// 模拟获取交易详情
	details := map[string]interface{}{
		"transaction_id": id,
		"amount":         100.0,
		"currency":       "CNY",
		"status":         "completed",
		"timestamp":      "2024-01-03T10:00:00Z",
	}

	return details, nil
}

// ========== 实际应用场景 ==========

// 第三方库适配
type ThirdPartyWeatherAPI struct{}

func (api *ThirdPartyWeatherAPI) GetWeatherData(city string, units string) map[string]interface{} {
	// 模拟第三方API返回的数据格式
	return map[string]interface{}{
		"location":   city,
		"temp":       25.5,
		"humidity":   60,
		"conditions": "sunny",
		"wind_speed": 10.5,
		"units":      units,
	}
}

// 本地应用期望的统一天气接口
type WeatherService interface {
	GetCurrentWeather(city string) (Temperature, error)
	GetForecast(city string, days int) ([]ForecastDay, error)
}

type Temperature struct {
	Value float64
	Unit  string
}

type ForecastDay struct {
	Date        string
	High        float64
	Low         float64
	Description string
}

// 天气API适配器
type WeatherAdapter struct {
	api *ThirdPartyWeatherAPI
}

func NewWeatherAdapter(api *ThirdPartyWeatherAPI) *WeatherAdapter {
	return &WeatherAdapter{api: api}
}

func (a *WeatherAdapter) GetCurrentWeather(city string) (Temperature, error) {
	data := a.api.GetWeatherData(city, "celsius")

	temp, ok := data["temp"].(float64)
	if !ok {
		return Temperature{}, fmt.Errorf("无法获取温度数据")
	}

	return Temperature{
		Value: temp,
		Unit:  "Celsius",
	}, nil
}

func (a *WeatherAdapter) GetForecast(city string, days int) ([]ForecastDay, error) {
	forecast := make([]ForecastDay, days)

	for i := 0; i < days; i++ {
		day := fmt.Sprintf("2024-01-%02d", i+1)
		forecast[i] = ForecastDay{
			Date:        day,
			High:        25 + float64(i),
			Low:         15 + float64(i),
			Description: "晴朗",
		}
	}

	return forecast, nil
}

// 数据库适配器
type LegacyDatabase struct {
	data map[string]map[string]string
}

func NewLegacyDatabase() *LegacyDatabase {
	return &LegacyDatabase{
		data: make(map[string]map[string]string),
	}
}

func (db *LegacyDatabase) LegacyGet(table, id string) (map[string]string, error) {
	if tableData, exists := db.data[table]; exists {
		if record, exists := tableData[id]; exists {
			return map[string]string{"data": record}, nil
		}
	}
	return nil, fmt.Errorf("记录未找到")
}

func (db *LegacyDatabase) LegacyInsert(table, id string, record map[string]string) error {
	if db.data[table] == nil {
		db.data[table] = make(map[string]string)
	}
	db.data[table][id] = record["data"]
	return nil
}

type ModernDatabase interface {
	Query(sql string) ([]map[string]interface{}, error)
	Execute(sql string) error
}

type DatabaseAdapter struct {
	legacy *LegacyDatabase
}

func NewDatabaseAdapter(legacy *LegacyDatabase) *DatabaseAdapter {
	return &DatabaseAdapter{legacy: legacy}
}

func (a *DatabaseAdapter) Query(sql string) ([]map[string]interface{}, error) {
	// 简单解析SQL语句
	if strings.HasPrefix(strings.ToUpper(sql), "SELECT") {
		// 模拟从legacy数据库获取数据
		record, err := a.legacy.LegacyGet("users", "1")
		if err != nil {
			return nil, err
		}

		result := []map[string]interface{}{
			{
				"id":    "1",
				"name":  record["data"],
				"email": "user@example.com",
			},
		}
		return result, nil
	}
	return nil, fmt.Errorf("不支持的查询类型")
}

func (a *DatabaseAdapter) Execute(sql string) error {
	if strings.HasPrefix(strings.ToUpper(sql), "INSERT") {
		// 模拟插入数据到legacy数据库
		err := a.legacy.LegacyInsert("users", "2", map[string]string{
			"data": "新用户",
		})
		if err != nil {
			return err
		}
		fmt.Println("数据插入成功")
		return nil
	}
	return fmt.Errorf("不支持的执行类型")
}

// 日志系统适配器
// type Logger interface {
// 	Info(msg string)
// 	Error(msg string)
// 	Debug(msg string)
// }

type ModernLogger struct{}

func (l *ModernLogger) Info(msg string) {
	fmt.Printf("[INFO] %s\n", msg)
}

func (l *ModernLogger) Error(msg string) {
	fmt.Printf("[ERROR] %s\n", msg)
}

func (l *ModernLogger) Debug(msg string) {
	fmt.Printf("[DEBUG] %s\n", msg)
}

type LegacyLogSystem struct {
	logs []string
}

func (ls *LegacyLogSystem) Log(message string) {
	ls.logs = append(ls.logs, message)
	fmt.Printf("[LEGACY] %s\n", message)
}

func (ls *LegacyLogSystem) GetLogs() []string {
	return ls.logs
}

type LoggerAdapter struct {
	legacy *LegacyLogSystem
}

func NewLoggerAdapter(legacy *LegacyLogSystem) *LoggerAdapter {
	return &LoggerAdapter{legacy: legacy}
}

func (a *LoggerAdapter) Info(msg string) {
	a.legacy.Log("INFO: " + msg)
}

func (a *LoggerAdapter) Error(msg string) {
	a.legacy.Log("ERROR: " + msg)
}

func (a *LoggerAdapter) Debug(msg string) {
	a.legacy.Log("DEBUG: " + msg)
}

// ========== 演示函数 ==========

func demonstrateAdapterWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	_ = &OldPaymentSystem{}

	// 问题：无法直接使用期望的新接口
	fmt.Println("尝试使用新接口调用旧系统...")
	// 下面这行代码会编译错误：
	// err := ProcessPaymentWithModernInterface(oldSystem, 100.0)

	fmt.Println("问题：")
	fmt.Println("1. 现有接口与期望接口不匹配")
	fmt.Println("2. 需要修改现有代码才能适配")
	fmt.Println("3. 破坏现有系统的稳定性")
	fmt.Println("4. 客户端代码需要适配不同的接口")
}

func demonstrateAdapterWithPattern() {
	fmt.Println("\n=== 使用设计模式的优点 ===")

	// 支付系统适配器演示
	fmt.Println("1. 支付系统适配器演示:")
	oldSystem := &OldPaymentSystem{}
	adapter := NewPaymentAdapter(oldSystem)

	err := ProcessPaymentWithModernInterface(adapter, 100.0)
	if err != nil {
		fmt.Printf("支付失败: %v\n", err)
	}

	err = adapter.ProcessRefund(50.0, "CNY", "用户取消")
	if err != nil {
		fmt.Printf("退款失败: %v\n", err)
	}

	// 天气API适配�?	fmt.Println("\n2. 天气API适配�?")
	thirdPartyAPI := &ThirdPartyWeatherAPI{}
	weatherAdapter := NewWeatherAdapter(thirdPartyAPI)

	temp, err := weatherAdapter.GetCurrentWeather("北京")
	if err == nil {
		fmt.Printf("当前温度: %.1f%s\n", temp.Value, temp.Unit)
	}

	forecast, err := weatherAdapter.GetForecast("北京", 3)
	if err == nil {
		fmt.Println("天气预报:")
		for _, day := range forecast {
			fmt.Printf("  %s: 高温%.1f°，低温%.1f°%s\n",
				day.Date, day.High, day.Low, day.Description)
		}
	}

	// 数据库适配�?	fmt.Println("\n3. 数据库适配�?")
	legacyDB := NewLegacyDatabase()
	dbAdapter := NewDatabaseAdapter(legacyDB)

	// 模拟插入数据
	err = dbAdapter.Execute("INSERT INTO users (id, name) VALUES (2, '新用�?)")
	if err != nil {
		fmt.Printf("执行失败: %v\n", err)
	}

	// 查询数据
	results, err := dbAdapter.Query("SELECT * FROM users WHERE id = 1")
	if err == nil {
		fmt.Println("查询结果:")
		for _, row := range results {
			fmt.Printf("  %v\n", row)
		}
	}

	// 日志系统适配�?	fmt.Println("\n4. 日志系统适配�?")
	legacyLog := &LegacyLogSystem{}
	loggerAdapter := NewLoggerAdapter(legacyLog)

	loggerAdapter.Info("应用程序启动")
	loggerAdapter.Error("模拟错误消息")
	loggerAdapter.Debug("调试信息")

	fmt.Printf("遗留系统日志数量: %d\n", len(legacyLog.GetLogs()))
}

// 这个文件演示了适配器模式的使用
// 运行此文件：go run adapter.go
