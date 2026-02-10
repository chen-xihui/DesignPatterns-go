package designpatterns

import (
	"errors"
	"fmt"
)

// ========== 工厂方法模式 (Factory Method Pattern) ==========
// 工厂方法模式定义了一个创建对象的接口，但由子类决定实例化哪个类�?// 工厂方法模式让类的实例化延迟到子类，工厂方法模式用于创建对象，而不需要指定具体类�?//
// 优势�?// 1. 遵循开闭原则：添加新产品时，无需修改现有代码
// 2. 避免直接实例化具体类：客户端只与抽象接口交互
// 3. 单一职责原则：创建对象的职责由工厂承�?// 4. 依赖倒置原则：高层模块不依赖于低层模块，都依赖于抽象
// 5. 解耦客户端和具体实现：客户端不需要知道具体类的名�?//
// 劣势�?// 1. 增加额外类：每个具体产品都需要一个具体工�?// 2. 引入抽象层次：增加了代码的抽象层�?// 3. 可能增加系统复杂性：需要创建工厂和产品两个抽象�?// 4. 需要创建工厂和产品层次结构：增加了系统复杂�?// 5. 过度使用可能使代码更加复杂：如果产品种类不多，可能没必要使用工厂模式
//
// 适用场景�?// 1. 当一个类不知道它所必须创建的对象的类的时�?// 2. 当一个类希望由它的子类来指定创建它所创建的对象的时�?// 3. 当类将创建对象的职责委托给多个帮助子类中的某一个，并且你希望将哪一个帮助子类是代理者这一信息局部化的时�?// 4. 当需要创建对象而不暴露具体创建逻辑�?// 5. 当需要简化复杂对象的创建过程�?
// ========== 不使用设计模式的劣势 ==========

type PaymentMethod int

const (
	CreditCard PaymentMethod = iota
	DebitCard
	PayPal
	Bitcoin
)

// 问题：大量if-else分支，难以维�?func ProcessPaymentBad(method PaymentMethod, amount float64) error {
	if method == CreditCard {
		fmt.Printf("处理信用卡支�? %.2f元\n", amount)
		// 信用卡支付逻辑
		return nil
	} else if method == DebitCard {
		fmt.Printf("处理借记卡支�? %.2f元\n", amount)
		// 借记卡支付逻辑
		return nil
	} else if method == PayPal {
		fmt.Printf("处理PayPal支付: %.2f元\n", amount)
		// PayPal支付逻辑
		return nil
	} else if method == Bitcoin {
		fmt.Printf("处理比特币支�? %.2f元\n", amount)
		// 比特币支付逻辑
		return nil
	}
	return errors.New("不支持的支付方式")
}

// ========== 使用设计模式的改�?==========

type Payment interface {
	Process(amount float64) error
	GetDetails() string
}

// 信用卡支�?type CreditCardPayment struct {
	cardNumber string
	holderName string
}

func (p *CreditCardPayment) Process(amount float64) error {
	fmt.Printf("信用卡支�? %.2f�?(卡号: %s)\n", amount, p.cardNumber)
	return nil
}

func (p *CreditCardPayment) GetDetails() string {
	return fmt.Sprintf("信用�?- 持卡�? %s", p.holderName)
}

// 借记卡支�?type DebitCardPayment struct {
	cardNumber string
	pin        string
}

func (p *DebitCardPayment) Process(amount float64) error {
	fmt.Printf("借记卡支�? %.2f�?(卡号: %s)\n", amount, p.cardNumber)
	return nil
}

func (p *DebitCardPayment) GetDetails() string {
	return fmt.Sprintf("借记�?- 卡号: %s", p.cardNumber)
}

// PayPal支付
type PayPalPayment struct {
	email string
}

func (p *PayPalPayment) Process(amount float64) error {
	fmt.Printf("PayPal支付: %.2f�?(邮箱: %s)\n", amount, p.email)
	return nil
}

func (p *PayPalPayment) GetDetails() string {
	return fmt.Sprintf("PayPal - 邮箱: %s", p.email)
}

// 比特币支�?type BitcoinPayment struct {
	walletAddress string
}

func (p *BitcoinPayment) Process(amount float64) error {
	fmt.Printf("比特币支�? %.2f�?(钱包: %s)\n", amount, p.walletAddress)
	return nil
}

func (p *BitcoinPayment) GetDetails() string {
	return fmt.Sprintf("比特�?- 钱包: %s", p.walletAddress)
}

// 简单工�?type PaymentFactory struct{}

func (f *PaymentFactory) CreatePayment(method PaymentMethod) (Payment, error) {
	switch method {
	case CreditCard:
		return &CreditCardPayment{
			cardNumber: "1234-5678-9012-3456",
			holderName: "张三",
		}, nil
	case DebitCard:
		return &DebitCardPayment{
			cardNumber: "9876-5432-1098-7654",
			pin:        "1234",
		}, nil
	case PayPal:
		return &PayPalPayment{
			email: "user@example.com",
		}, nil
	case Bitcoin:
		return &BitcoinPayment{
			walletAddress: "1A2B3C4D5E6F",
		}, nil
	default:
		return nil, errors.New("不支持的支付方式")
	}
}

// 抽象工厂（用于创建相关对象族�?type PaymentGatewayFactory interface {
	CreateProcessor() PaymentProcessor
	CreateValidator() PaymentValidator
}

// 信用卡支付网关工�?type CreditCardGatewayFactory struct{}

func (f *CreditCardGatewayFactory) CreateProcessor() PaymentProcessor {
	return &CreditCardProcessor{}
}

func (f *CreditCardGatewayFactory) CreateValidator() PaymentValidator {
	return &CreditCardValidator{}
}

type PaymentProcessor interface {
	ProcessTransaction(amount float64, payment Payment) error
}

type PaymentValidator interface {
	Validate(payment Payment) bool
}

// 具体实现
type CreditCardProcessor struct{}

func (p *CreditCardProcessor) ProcessTransaction(amount float64, payment Payment) error {
	fmt.Printf("处理信用卡交�? %.2f元\n", amount)
	return payment.Process(amount)
}

type CreditCardValidator struct{}

func (v *CreditCardValidator) Validate(payment Payment) bool {
	switch p := payment.(type) {
	case *CreditCardPayment:
		return len(p.cardNumber) == 19 && p.holderName != ""
	}
	return false
}

// ========== 实际应用场景 ==========

// 消息发送器工厂
type MessageType int

const (
	Email MessageType = iota
	SMS
	Push
	Slack
)

type FactoryMessageSender interface {
	Send(message string) error
	GetStatus() string
}

type FactoryEmailSender struct {
	smtpServer string
	port       int
}

func (s *FactoryEmailSender) Send(message string) error {
	fmt.Printf("发送邮�? %s via %s:%d\n", message, s.smtpServer, s.port)
	return nil
}

func (s *FactoryEmailSender) GetStatus() string {
	return "邮件发送成�?
}

type FactorySMSSender struct {
	apiKey string
}

func (s *FactorySMSSender) Send(message string) error {
	fmt.Printf("发送短�? %s\n", message)
	return nil
}

func (s *FactorySMSSender) GetStatus() string {
	return "短信发送成�?
}

type MessageSenderFactory struct{}

func (f *MessageSenderFactory) CreateSender(msgType MessageType) (FactoryMessageSender, error) {
	switch msgType {
	case Email:
		return &FactoryEmailSender{
			smtpServer: "smtp.gmail.com",
			port:       587,
		}, nil
	case SMS:
		return &FactorySMSSender{
			apiKey: "your-api-key",
		}, nil
	case Push:
		return &FactoryPushSender{}, nil
	case Slack:
		return &SlackSender{}, nil
	default:
		return nil, errors.New("不支持的消息类型")
	}
}

// 占位符实�?type FactoryPushSender struct{}

func (s *FactoryPushSender) Send(message string) error {
	fmt.Printf("发送推�? %s\n", message)
	return nil
}

func (s *FactoryPushSender) GetStatus() string {
	return "推送发送成�?
}

type SlackSender struct{}

func (s *SlackSender) Send(message string) error {
	fmt.Printf("Slack消息: %s\n", message)
	return nil
}

func (s *SlackSender) GetStatus() string {
	return "Slack消息发送成�?
}

// ========== 演示函数 ==========

func demonstrateFactoryWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	err := ProcessPaymentBad(CreditCard, 100.0)
	if err != nil {
		fmt.Printf("支付失败: %v\n", err)
	}

	err = ProcessPaymentBad(PayPal, 50.0)
	if err != nil {
		fmt.Printf("支付失败: %v\n", err)
	}

	fmt.Println("问题�?)
	fmt.Println("1. 需要修改ProcessPaymentBad函数来添加新的支付方�?)
	fmt.Println("2. 函数会越来越复杂，难以维�?)
	fmt.Println("3. 违反开闭原�?)
}

func demonstrateFactoryWithPattern() {
	fmt.Println("\n=== 使用设计模式的优�?===")

	// 简单工厂演�?	factory := &PaymentFactory{}

	// 信用卡支�?	payment1, _ := factory.CreatePayment(CreditCard)
	fmt.Printf("支付详情: %s\n", payment1.GetDetails())
	err := payment1.Process(100.0)
	if err != nil {
		fmt.Printf("支付失败: %v\n", err)
	}

	// PayPal支付
	payment2, _ := factory.CreatePayment(PayPal)
	fmt.Printf("支付详情: %s\n", payment2.GetDetails())
	err = payment2.Process(50.0)
	if err != nil {
		fmt.Printf("支付失败: %v\n", err)
	}

	// 消息发送器工厂演示
	msgFactory := &MessageSenderFactory{}

	emailSender, _ := msgFactory.CreateSender(Email)
	err = emailSender.Send("欢迎使用我们的服务！")
	fmt.Printf("邮件状�? %s\n", emailSender.GetStatus())

	smsSender, _ := msgFactory.CreateSender(SMS)
	err = smsSender.Send("您的验证码是: 123456")
	fmt.Printf("短信状�? %s\n", smsSender.GetStatus())

	// 抽象工厂演示
	ccFactory := &CreditCardGatewayFactory{}
	processor := ccFactory.CreateProcessor()
	validator := ccFactory.CreateValidator()

	ccPayment, _ := factory.CreatePayment(CreditCard)
	fmt.Printf("验证结果: %v\n", validator.Validate(ccPayment))
	err = processor.ProcessTransaction(200.0, ccPayment)
	if err != nil {
		fmt.Printf("交易失败: %v\n", err)
	}
}

