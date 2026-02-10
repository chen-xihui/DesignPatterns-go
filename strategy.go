package designpatterns

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// ========== 策略模式 (Strategy Pattern) ==========
// 策略模式定义了一系列算法，把它们一个个封装起来，并且使它们可相互替换。策略模式让算法的变化不会影响到使用算法的客户�?//
// 优势�?// 1. 符合开闭原则：可以在不修改原有系统的基础上增加新的策�?// 2. 避免使用多重条件判断：使用多态来替代条件判断
// 3. 提高了算法的保密性和安全性：客户端不需要知道具体策略的实现
// 4. 提供了管理相关算法族的办法：策略类层次可以定义一个公共的接口，使它们的用法一�?//
// 劣势�?// 1. 客户端必须了解不同的策略：增加了客户端的复杂�?// 2. 策略类数量增多：每个策略都需要一个类，增加系统复杂度
// 3. 可能导致对象过多：每个具体策略类都会创建一个对�?//
// 适用场景�?// 1. 一个系统需要动态地在几种算法中选择一�?// 2. 避免使用难以维护的多重条件选择语句
// 3. 希望让客户知道相关的算法族是如何工作�?
// ================ 不使用设计模式的劣势 ================

// 如果不使用策略模式，我们可能会写出如下代码：
type Order struct {
	ID         string
	Total      float64
	CreateTime time.Time
}

type PaymentProcessor struct{}

func (p PaymentProcessor) ProcessPayment(order *Order, paymentMethod string) {
	if paymentMethod == "credit_card" {
		fmt.Printf("使用信用卡支付订�?%s, 金额: %.2f\n", order.ID, order.Total)
		// 信用卡支付逻辑
	} else if paymentMethod == "debit_card" {
		fmt.Printf("使用借记卡支付订�?%s, 金额: %.2f\n", order.ID, order.Total)
		// 借记卡支付逻辑
	} else if paymentMethod == "paypal" {
		fmt.Printf("使用PayPal支付订单 %s, 金额: %.2f\n", order.ID, order.Total)
		// PayPal支付逻辑
	} else if paymentMethod == "wechat_pay" {
		fmt.Printf("使用微信支付订单 %s, 金额: %.2f\n", order.ID, order.Total)
		// 微信支付逻辑
	} else if paymentMethod == "alipay" {
		fmt.Printf("使用支付宝支付订�?%s, 金额: %.2f\n", order.ID, order.Total)
		// 支付宝支付逻辑
	} else {
		fmt.Printf("不支持的支付方式: %s\n", paymentMethod)
	}
}

// 不使用策略模式的排序示例
type Product struct {
	Name  string
	Price float64
	Stock int
}

func SortProducts(products []Product, sortType string) []Product {
	if sortType == "name_asc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Name < products[j].Name
		})
	} else if sortType == "name_desc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Name > products[j].Name
		})
	} else if sortType == "price_asc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Price < products[j].Price
		})
	} else if sortType == "price_desc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Price > products[j].Price
		})
	} else if sortType == "stock_asc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Stock < products[j].Stock
		})
	} else if sortType == "stock_desc" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Stock > products[j].Stock
		})
	}
	return products
}

// ================ 使用策略模式的改进实�?================

// 策略接口 - 支付策略
type PaymentStrategy interface {
	ProcessPayment(order *Order)
	GetMethodName() string
}

// 具体策略 - 信用卡支�?type CreditCardPayment struct {
	CardNumber string
	CVV        string
	HolderName string
}

func (c *CreditCardPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用信用卡支付订�?%s, 金额: %.2f, 卡号: %s\n", order.ID, order.Total, c.CardNumber)
	// 信用卡支付逻辑
}

func (c *CreditCardPayment) GetMethodName() string {
	return "信用卡支�?
}

// 具体策略 - 借记卡支�?type DebitCardPayment struct {
	CardNumber string
	CVV        string
	HolderName string
}

func (d *DebitCardPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用借记卡支付订�?%s, 金额: %.2f, 卡号: %s\n", order.ID, d.CardNumber, d.CardNumber)
	// 借记卡支付逻辑
}

func (d *DebitCardPayment) GetMethodName() string {
	return "借记卡支�?
}

// 具体策略 - PayPal支付
type PayPalPayment struct {
	Email    string
	Password string
}

func (p *PayPalPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用PayPal支付订单 %s, 金额: %.2f, 账户: %s\n", order.ID, order.Total, p.Email)
	// PayPal支付逻辑
}

func (p *PayPalPayment) GetMethodName() string {
	return "PayPal支付"
}

// 具体策略 - 微信支付
type WeChatPayment struct {
	OpenID string
}

func (w *WeChatPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用微信支付订单 %s, 金额: %.2f\n", order.ID, order.Total)
	// 微信支付逻辑
}

func (w *WeChatPayment) GetMethodName() string {
	return "微信支付"
}

// 具体策略 - 支付宝支�?type AlipayPayment struct {
	Account string
}

func (a *AlipayPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用支付宝支付订�?%s, 金额: %.2f, 账户: %s\n", order.ID, order.Total, a.Account)
	// 支付宝支付逻辑
}

func (a *AlipayPayment) GetMethodName() string {
	return "支付宝支�?
}

// 上下�?- 支付处理�?type PaymentProcessorV2 struct {
	strategy PaymentStrategy
}

func (p *PaymentProcessorV2) SetStrategy(strategy PaymentStrategy) {
	p.strategy = strategy
}

func (p *PaymentProcessorV2) ProcessPayment(order *Order) {
	if p.strategy == nil {
		fmt.Println("未设置支付策�?)
		return
	}
	p.strategy.ProcessPayment(order)
}

// 排序策略接口
type SortStrategy interface {
	Sort(products []Product) []Product
	Name() string
}

// 具体策略 - 按名称升序排�?type SortByNameAsc struct{}

func (s *SortByNameAsc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name < sorted[j].Name
	})
	return sorted
}

func (s *SortByNameAsc) Name() string {
	return "名称升序"
}

// 具体策略 - 按名称降序排�?type SortByNameDesc struct{}

func (s *SortByNameDesc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name > sorted[j].Name
	})
	return sorted
}

func (s *SortByNameDesc) Name() string {
	return "名称降序"
}

// 具体策略 - 按价格升序排�?type SortByPriceAsc struct{}

func (s *SortByPriceAsc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Price < sorted[j].Price
	})
	return sorted
}

func (s *SortByPriceAsc) Name() string {
	return "价格升序"
}

// 具体策略 - 按价格降序排�?type SortByPriceDesc struct{}

func (s *SortByPriceDesc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Price > sorted[j].Price
	})
	return sorted
}

func (s *SortByPriceDesc) Name() string {
	return "价格降序"
}

// 具体策略 - 按库存升序排�?type SortByStockAsc struct{}

func (s *SortByStockAsc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Stock < sorted[j].Stock
	})
	return sorted
}

func (s *SortByStockAsc) Name() string {
	return "库存升序"
}

// 具体策略 - 按库存降序排�?type SortByStockDesc struct{}

func (s *SortByStockDesc) Sort(products []Product) []Product {
	sorted := make([]Product, len(products))
	copy(sorted, products)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Stock > sorted[j].Stock
	})
	return sorted
}

func (s *SortByStockDesc) Name() string {
	return "库存降序"
}

// 具体策略 - 加密货币支付
type CryptocurrencyPayment struct {
	WalletAddress string
	Currency      string
}

func (c *CryptocurrencyPayment) ProcessPayment(order *Order) {
	fmt.Printf("使用%s支付订单 %s, 金额: %.2f, 钱包地址: %s\n",
		c.Currency, order.ID, order.Total, c.WalletAddress)
}

func (c *CryptocurrencyPayment) GetMethodName() string {
	return "加密货币支付"
}

// 上下�?- 产品管理�?type ProductManager struct {
	products     []Product
	sortStrategy SortStrategy
}

func (pm *ProductManager) SetSortStrategy(strategy SortStrategy) {
	pm.sortStrategy = strategy
}

func (pm *ProductManager) SortProducts() []Product {
	if pm.sortStrategy == nil {
		fmt.Println("未设置排序策�?)
		return pm.products
	}

	sorted := pm.sortStrategy.Sort(pm.products)
	return sorted
}

func (pm *ProductManager) AddProduct(product Product) {
	pm.products = append(pm.products, product)
}

// ================ 实际应用场景 ================

// 1. 电商平台的支付系�?// 不同的支付方式（信用卡、借记卡、PayPal、微信支付、支付宝等）可以使用策略模式来管�?// 客户端只需要与支付策略接口交互，不需要了解具体的支付实现

// 2. 电商平台的商品排序系�?// 可以根据不同字段（价格、名称、库存等）和方向（升序、降序）进行排序
// 使用策略模式可以方便地切换排序算�?
// 3. 物流配送的计费策略
// 不同地区、不同重量的包裹有不同的计费策略
// 策略模式可以让系统在运行时选择最合适的计费策略

// 4. 图像处理算法
// 不同格式的图片需要不同的处理算法（压缩、增强、格式转换等�?// 策略模式可以让我们在运行时选择最合适的处理算法

// 5. 缓存策略
// 不同的数据访问模式需要不同的缓存策略（LRU、LFU、FIFO等）
// 策略模式可以在运行时选择最合适的缓存策略

// ================ 演示函数 ================

// 演示不使用设计模式的劣势
func demonstrateWithoutStrategy() {
	fmt.Println("=============== 不使用设计模式的劣势 ================")

	// 支付处理示例
	processor := PaymentProcessor{}
	order := &Order{
		ID:         "O001",
		Total:      199.99,
		CreateTime: time.Now(),
	}

	fmt.Println("使用多种支付方式处理订单:")
	processor.ProcessPayment(order, "credit_card")
	processor.ProcessPayment(order, "paypal")
	processor.ProcessPayment(order, "wechat_pay")

	// 排序示例
	products := []Product{
		{Name: "iPhone", Price: 999.99, Stock: 50},
		{Name: "Samsung", Price: 899.99, Stock: 30},
		{Name: "Xiaomi", Price: 599.99, Stock: 80},
	}

	fmt.Println("\n原始商品列表:")
	for _, p := range products {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}

	fmt.Println("\n使用不同方式排序:")
	fmt.Println("按名称升�?")
	SortProducts(products, "name_asc")
	for _, p := range products {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}

	fmt.Println("\n按价格降�?")
	SortProducts(products, "price_desc")
	for _, p := range products {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}
}

// 演示使用策略模式的改�?func demonstrateWithStrategy() {
	fmt.Println("\n=============== 使用策略模式的改�?================")

	// 支付策略示例
	processor := &PaymentProcessorV2{}

	order := &Order{
		ID:         "O002",
		Total:      299.99,
		CreateTime: time.Now(),
	}

	// 设置信用卡支付策�?	processor.SetStrategy(&CreditCardPayment{
		CardNumber: "**** **** **** 1234",
		CVV:        "123",
		HolderName: "张三",
	})
	fmt.Println("切换支付策略:")
	processor.ProcessPayment(order)

	// 切换到PayPal支付策略
	processor.SetStrategy(&PayPalPayment{
		Email:    "user@example.com",
		Password: "password",
	})
	processor.ProcessPayment(order)

	// 切换到微信支付策�?	processor.SetStrategy(&WeChatPayment{
		OpenID: "wx_openid_123456",
	})
	processor.ProcessPayment(order)

	// 商品排序策略示例
	manager := &ProductManager{
		products: []Product{
			{Name: "iPhone", Price: 999.99, Stock: 50},
			{Name: "Samsung", Price: 899.99, Stock: 30},
			{Name: "Xiaomi", Price: 599.99, Stock: 80},
		},
	}

	fmt.Println("\n使用不同排序策略:")
	manager.SetSortStrategy(&SortByNameAsc{})
	fmt.Println("按名称升序排�?")
	sorted := manager.SortProducts()
	for _, p := range sorted {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}

	manager.SetSortStrategy(&SortByPriceDesc{})
	fmt.Println("\n按价格降序排�?")
	sorted = manager.SortProducts()
	for _, p := range sorted {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}

	manager.SetSortStrategy(&SortByStockDesc{})
	fmt.Println("\n按库存降序排�?")
	sorted = manager.SortProducts()
	for _, p := range sorted {
		fmt.Printf("- %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
	}
}

// 演示并发场景下的策略模式
func demonstrateConcurrentStrategy() {
	fmt.Println("\n=============== 并发场景下的策略模式 ================")

	// 模拟并发支付处理
	var wg sync.WaitGroup
	processor := &PaymentProcessorV2{}

	paymentMethods := []PaymentStrategy{
		&CreditCardPayment{CardNumber: "****1234"},
		&PayPalPayment{Email: "user1@example.com"},
		&WeChatPayment{OpenID: "wx1"},
		&AlipayPayment{Account: "user1@alipay.com"},
	}

	for i, method := range paymentMethods {
		wg.Add(1)
		go func(index int, strategy PaymentStrategy) {
			defer wg.Done()

			processor.SetStrategy(strategy)
			order := &Order{
				ID:    fmt.Sprintf("O%03d", index+1),
				Total: float64(100 + index*50),
			}

			fmt.Printf("线程 %d: %s\n", index+1, strategy.GetMethodName())
			processor.ProcessPayment(order)

			// 模拟处理时间
			time.Sleep(100 * time.Millisecond)
		}(i, method)
	}

	wg.Wait()
	fmt.Println("所有支付处理完�?)
}

// 策略模式的优点演�?func demonstrateStrategyAdvantages() {
	fmt.Println("\n=============== 策略模式的优�?================")

	// 1. 符合开闭原�?	fmt.Println("1. 符合开闭原�?- 可以轻松添加新的支付方式而无需修改现有代码:")

	// 新增一种支付方�?	processor := &PaymentProcessorV2{}
	cryptoStrategy := &CryptocurrencyPayment{
		WalletAddress: "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
		Currency:      "Bitcoin",
	}
	processor.SetStrategy(cryptoStrategy)

	order := &Order{ID: "O100", Total: 499.99}
	processor.ProcessPayment(order)

	// 2. 消除条件语句
	fmt.Println("\n2. 消除条件语句 - 避免了大量的if-else或switch-case:")

	// 3. 运行时切换算�?	fmt.Println("3. 运行时切换算�?- 可以根据不同条件选择不同策略:")

	strategies := []SortStrategy{
		&SortByNameAsc{},
		&SortByPriceDesc{},
		&SortByStockAsc{},
	}

	products := []Product{
		{Name: "iPhone", Price: 999.99, Stock: 50},
		{Name: "Samsung", Price: 899.99, Stock: 30},
		{Name: "Xiaomi", Price: 599.99, Stock: 80},
	}

	manager := &ProductManager{products: products}

	for i, strategy := range strategies {
		manager.SetSortStrategy(strategy)
		fmt.Printf("\n使用策略 %d - %s:\n", i+1, strategy.Name())
		sorted := manager.SortProducts()
		for _, p := range sorted {
			fmt.Printf("  - %s: ¥%.2f (库存: %d)\n", p.Name, p.Price, p.Stock)
		}
	}
}

// 主函�?func main() {
	demonstrateWithoutStrategy()
	demonstrateWithStrategy()
	demonstrateConcurrentStrategy()
	demonstrateStrategyAdvantages()
}

