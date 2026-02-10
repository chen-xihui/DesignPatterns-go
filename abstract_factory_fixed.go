package designpatterns

import (
	"fmt"
)

// ========== 抽象工厂模式 (Abstract Factory Pattern) ==========
// 抽象工厂模式提供了一种创建相关或依赖对象族的接口，而无需指定它们的具体类
// 抽象工厂模式将工厂对象的创建与工厂方法中创建的对象的使用分离
//
// 优势：
// 1. 保证产品族的一致性：确保相关或相互依赖的对象一起创建
// 2. 隔离具体类：客户端代码只与抽象接口交互，不关心具体实现
// 3. 易于交换产品族：可以在运行时切换产品
// 4. 促进产品间的一致性：抽象工厂确保产品间的兼容性
// 5. 符合开闭原则：可以添加新的产品族而无需修改现有代码
//
// 劣势：
// 1. 难以扩展新产品：如果需要添加新产品，抽象工厂和所有具体工厂都需要修改
// 2. 产品族过多时复杂度增加：产品族的数量会导致类的数量增加
// 3. 违反了开闭原则中的部分内容：对产品族扩展开放，但对产品修改封闭
//
// 适用场景：
// 1. 当需要确保产品族中的产品一起使用时
// 2. 当需要强调产品之间的约束
// 3. 当需要提供一致的接口来创建相关对象时
// 4. 当系统不依赖产品如何被创建、组合和表示
// ========== 不使用设计模式的劣势 ==========

// 问题：代码耦合度高，切换UI组件库需要大量修改
type ButtonBad interface {
	Render() string
}

type TextBoxBad interface {
	Render() string
}

type CheckBoxBad interface {
	Render() string
}

// Windows风格组件
type WindowsButtonBad struct{}

func (b *WindowsButtonBad) Render() string {
	return "[Windows风格按钮]"
}

type WindowsTextBoxBad struct{}

func (t *WindowsTextBoxBad) Render() string {
	return "[Windows风格文本框]"
}

type WindowsCheckBoxBad struct{}

func (c *WindowsCheckBoxBad) Render() string {
	return "[Windows风格复选框]"
}

// Mac风格组件
type MacButtonBad struct{}

func (b *MacButtonBad) Render() string {
	return "[Mac风格按钮]"
}

type MacTextBoxBad struct{}

func (t *MacTextBoxBad) Render() string {
	return "[Mac风格文本框]"
}

type MacCheckBoxBad struct{}

func (c *MacCheckBoxBad) Render() string {
	return "[Mac风格复选框]"
}

// 问题：客户端需要根据风格创建具体组件，违反开闭原则
func CreateUIComponentBad(style string, componentType string) interface{} {
	if style == "windows" {
		switch componentType {
		case "button":
			return &WindowsButtonBad{}
		case "textbox":
			return &WindowsTextBoxBad{}
		case "checkbox":
			return &WindowsCheckBoxBad{}
		}
	} else if style == "mac" {
		switch componentType {
		case "button":
			return &MacButtonBad{}
		case "textbox":
			return &MacTextBoxBad{}
		case "checkbox":
			return &MacCheckBoxBad{}
		}
	}
	return nil
}

// ========== 使用设计模式的改进 ==========

// 抽象产品接口
type Button interface {
	Render() string
	Click() string
}

type TextBox interface {
	Render() string
	GetText() string
	SetText(text string)
}

type CheckBox interface {
	Render() string
	IsChecked() bool
	SetChecked(checked bool)
}

// 具体产品：Windows风格
type WindowsButton struct {
	text string
}

func (b *WindowsButton) Render() string {
	return "[Windows风格按钮: " + b.text + "]"
}

func (b *WindowsButton) Click() string {
	return "Windows按钮被点击"
}

type WindowsTextBox struct {
	content string
}

func (t *WindowsTextBox) Render() string {
	return "[Windows风格文本框: " + t.content + "]"
}

func (t *WindowsTextBox) GetText() string {
	return t.content
}

func (t *WindowsTextBox) SetText(text string) {
	t.content = text
}

type WindowsCheckBox struct {
	checked bool
}

func (c *WindowsCheckBox) Render() string {
	status := "未选中"
	if c.checked {
		status = "已选中"
	}
	return "[Windows风格复选框: " + status + "]"
}

func (c *WindowsCheckBox) IsChecked() bool {
	return c.checked
}

func (c *WindowsCheckBox) SetChecked(checked bool) {
	c.checked = checked
}

// 具体产品：Mac风格
type MacButton struct {
	text string
}

func (b *MacButton) Render() string {
	return "[Mac风格按钮: " + b.text + "]"
}

func (b *MacButton) Click() string {
	return "Mac按钮被点击"
}

type MacTextBox struct {
	content string
}

func (t *MacTextBox) Render() string {
	return "[Mac风格文本框: " + t.content + "]"
}

func (t *MacTextBox) GetText() string {
	return t.content
}

func (t *MacTextBox) SetText(text string) {
	t.content = text
}

type MacCheckBox struct {
	checked bool
}

func (c *MacCheckBox) Render() string {
	status := "未选中"
	if c.checked {
		status = "已选中"
	}
	return "[Mac风格复选框: " + status + "]"
}

func (c *MacCheckBox) IsChecked() bool {
	return c.checked
}

func (c *MacCheckBox) SetChecked(checked bool) {
	c.checked = checked
}

// 抽象工厂接口
type GUIFactory interface {
	CreateButton() Button
	CreateTextBox() TextBox
	CreateCheckBox() CheckBox
}

// 具体工厂：Windows风格工厂
type WindowsFactory struct{}

func (f *WindowsFactory) CreateButton() Button {
	return &WindowsButton{text: "确定"}
}

func (f *WindowsFactory) CreateTextBox() TextBox {
	return &WindowsTextBox{content: "Windows文本框内容"}
}

func (f *WindowsFactory) CreateCheckBox() CheckBox {
	return &WindowsCheckBox{checked: false}
}

// 具体工厂：Mac风格工厂
type MacFactory struct{}

func (f *MacFactory) CreateButton() Button {
	return &MacButton{text: "OK"}
}

func (f *MacFactory) CreateTextBox() TextBox {
	return &MacTextBox{content: "Mac文本框内容"}
}

func (f *MacFactory) CreateCheckBox() CheckBox {
	return &MacCheckBox{checked: false}
}

// 工厂生产者
type FactoryProducer struct{}

func (p *FactoryProducer) GetFactory(factoryType string) (GUIFactory, error) {
	switch factoryType {
	case "windows":
		return &WindowsFactory{}, nil
	case "mac":
		return &MacFactory{}, nil
	default:
		return nil, fmt.Errorf("不支持的工厂类型: %s", factoryType)
	}
}

// ========== 数据库抽象工厂示例 ==========

type DatabaseType int

const (
	MySQL DatabaseType = iota
	PostgreSQL
)

// 抽象产品：数据库连接
type Connection interface {
	Connect() error
	Disconnect() error
	GetStatus() string
}

// 抽象产品：数据库命令
type DBCommand interface {
	Execute(query string) error
}

// 抽象产品：数据库事务
type Transaction interface {
	Begin() error
	Commit() error
	Rollback() error
}

// 具体产品：MySQL
type MySQLConnection struct{}

func (c *MySQLConnection) Connect() error {
	fmt.Println("MySQL连接建立")
	return nil
}

func (c *MySQLConnection) Disconnect() error {
	fmt.Println("MySQL连接断开")
	return nil
}

func (c *MySQLConnection) GetStatus() string {
	return "MySQL: 已连接"
}

type MySQLCommand struct{}

func (cmd *MySQLCommand) Execute(query string) error {
	fmt.Printf("MySQL执行查询: %s\n", query)
	return nil
}

type MySQLTransaction struct {
	active bool
}

func (t *MySQLTransaction) Begin() error {
	t.active = true
	fmt.Println("MySQL事务开始")
	return nil
}

func (t *MySQLTransaction) Commit() error {
	t.active = false
	fmt.Println("MySQL事务提交")
	return nil
}

func (t *MySQLTransaction) Rollback() error {
	t.active = false
	fmt.Println("MySQL事务回滚")
	return nil
}

// 具体产品：PostgreSQL
type PostgreSQLConnection struct{}

func (c *PostgreSQLConnection) Connect() error {
	fmt.Println("PostgreSQL连接建立")
	return nil
}

func (c *PostgreSQLConnection) Disconnect() error {
	fmt.Println("PostgreSQL连接断开")
	return nil
}

func (c *PostgreSQLConnection) GetStatus() string {
	return "PostgreSQL: 已连接"
}

type PostgreSQLCommand struct{}

func (cmd *PostgreSQLCommand) Execute(query string) error {
	fmt.Printf("PostgreSQL执行查询: %s\n", query)
	return nil
}

type PostgreSQLTransaction struct {
	active bool
}

func (t *PostgreSQLTransaction) Begin() error {
	t.active = true
	fmt.Println("PostgreSQL事务开始")
	return nil
}

func (t *PostgreSQLTransaction) Commit() error {
	t.active = false
	fmt.Println("PostgreSQL事务提交")
	return nil
}

func (t *PostgreSQLTransaction) Rollback() error {
	t.active = false
	fmt.Println("PostgreSQL事务回滚")
	return nil
}

// 数据库工厂接口
type DatabaseFactory interface {
	CreateConnection() Connection
	CreateCommand() DBCommand
	CreateTransaction() Transaction
}

// 具体工厂
type MySQLFactory struct{}

func (f *MySQLFactory) CreateConnection() Connection {
	return &MySQLConnection{}
}

func (f *MySQLFactory) CreateCommand() DBCommand {
	return &MySQLCommand{}
}

func (f *MySQLFactory) CreateTransaction() Transaction {
	return &MySQLTransaction{}
}

type PostgreSQLFactory struct{}

func (f *PostgreSQLFactory) CreateConnection() Connection {
	return &PostgreSQLConnection{}
}

func (f *PostgreSQLFactory) CreateCommand() DBCommand {
	return &PostgreSQLCommand{}
}

func (f *PostgreSQLFactory) CreateTransaction() Transaction {
	return &PostgreSQLTransaction{}
}

// 数据库工厂生产者
type DatabaseProducer struct{}

func (p *DatabaseProducer) GetFactory(dbType DatabaseType) DatabaseFactory {
	switch dbType {
	case MySQL:
		return &MySQLFactory{}
	case PostgreSQL:
		return &PostgreSQLFactory{}
	default:
		return nil
	}
}

// ========== 游戏角色装备抽象工厂示例 ==========

// 装备类型枚举
type EquipmentCategory int

const (
	WeaponType EquipmentCategory = iota
	ArmorType
	AccessoryType
)

// 抽象产品：游戏装备
type GameWeapon interface {
	GetName() string
	GetDamage() int
	GetDurability() int
}

type GameArmor interface {
	GetName() string
	GetDefense() int
	GetDurability() int
}

type GameAccessory interface {
	GetName() string
	GetEffect() string
}

// 具体产品：战士装备
type WarriorSword struct {
	name       string
	damage     int
	durability int
}

func (w *WarriorSword) GetName() string {
	return w.name
}

func (w *WarriorSword) GetDamage() int {
	return w.damage
}

func (w *WarriorSword) GetDurability() int {
	return w.durability
}

type HeavyArmor struct {
	name       string
	defense    int
	durability int
}

func (a *HeavyArmor) GetName() string {
	return a.name
}

func (a *HeavyArmor) GetDefense() int {
	return a.defense
}

func (a *HeavyArmor) GetDurability() int {
	return a.durability
}

type WarriorRing struct {
	name   string
	effect string
}

func (r *WarriorRing) GetName() string {
	return r.name
}

func (r *WarriorRing) GetEffect() string {
	return r.effect
}

// 具体产品：法师装备
type MagicStaff struct {
	name       string
	damage     int
	durability int
}

func (s *MagicStaff) GetName() string {
	return s.name
}

func (s *MagicStaff) GetDamage() int {
	return s.damage
}

func (s *MagicStaff) GetDurability() int {
	return s.durability
}

type MageRobe struct {
	name       string
	defense    int
	durability int
}

func (r *MageRobe) GetName() string {
	return r.name
}

func (r *MageRobe) GetDefense() int {
	return r.defense
}

func (r *MageRobe) GetDurability() int {
	return r.durability
}

type ManaAmulet struct {
	name   string
	effect string
}

func (a *ManaAmulet) GetName() string {
	return a.name
}

func (a *ManaAmulet) GetEffect() string {
	return a.effect
}

// 装备工厂接口
type EquipmentFactory interface {
	CreateWeapon() GameWeapon
	CreateArmor() GameArmor
	CreateAccessory() GameAccessory
}

// 具体工厂：战士装备工厂
type WarriorEquipmentFactory struct{}

func (f *WarriorEquipmentFactory) CreateWeapon() GameWeapon {
	return &WarriorSword{
		name:       "战士之剑",
		damage:     50,
		durability: 100,
	}
}

func (f *WarriorEquipmentFactory) CreateArmor() GameArmor {
	return &HeavyArmor{
		name:       "重甲",
		defense:    40,
		durability: 150,
	}
}

func (f *WarriorEquipmentFactory) CreateAccessory() GameAccessory {
	return &WarriorRing{
		name:   "战士之戒",
		effect: "增加攻击力10%",
	}
}

// 具体工厂：法师装备工厂
type MageEquipmentFactory struct{}

func (f *MageEquipmentFactory) CreateWeapon() GameWeapon {
	return &MagicStaff{
		name:       "法师法杖",
		damage:     30,
		durability: 80,
	}
}

func (f *MageEquipmentFactory) CreateArmor() GameArmor {
	return &MageRobe{
		name:       "法师长袍",
		defense:    25,
		durability: 120,
	}
}

func (f *MageEquipmentFactory) CreateAccessory() GameAccessory {
	return &ManaAmulet{
		name:   "法力护符",
		effect: "增加法力值200",
	}
}

// ========== 演示函数 ==========

func demonstrateWithoutPattern() {
	fmt.Println("\n=== 不使用设计模式的劣势 ===")

	// 需要根据风格和类型分别创建组件
	winButton := CreateUIComponentBad("windows", "button")
	winTextBox := CreateUIComponentBad("windows", "textbox")

	if btn, ok := winButton.(*WindowsButtonBad); ok {
		fmt.Printf("Windows按钮: %s\n", btn.Render())
	}
	if tb, ok := winTextBox.(*WindowsTextBoxBad); ok {
		fmt.Printf("Windows文本框: %s\n", tb.Render())
	}

	fmt.Println("问题：")
	fmt.Println("1. 客户端需要知道具体的类名")
	fmt.Println("2. 添加新的UI风格需要修改客户端代码")
	fmt.Println("3. 无法保证组件之间的兼容性")
	fmt.Println("4. 代码耦合度高，难以维护")
	fmt.Println("5. 违反开闭原则")
}

func demonstrateWithPattern() {
	fmt.Println("\n=== 使用设计模式的优点 ===")

	// UI工厂演示
	producer := &FactoryProducer{}

	// 创建Windows风格UI
	winFactory, _ := producer.GetFactory("windows")
	winButton := winFactory.CreateButton()
	winTextBox := winFactory.CreateTextBox()
	winCheckBox := winFactory.CreateCheckBox()

	fmt.Println("Windows风格UI组件:")
	fmt.Println(winButton.Render())
	fmt.Println(winTextBox.Render())

	winTextBox.SetText("Windows文本内容")
	fmt.Printf("更新后的文本内容: %s\n", winTextBox.Render())

	winCheckBox.SetChecked(true)
	fmt.Println(winCheckBox.Render())

	// 创建Mac风格UI
	macFactory, _ := producer.GetFactory("mac")
	macButton := macFactory.CreateButton()
	macTextBox := macFactory.CreateTextBox()
	macCheckBox := macFactory.CreateCheckBox()

	fmt.Println("\nMac风格UI组件:")
	fmt.Println(macButton.Render())
	fmt.Println(macTextBox.Render())

	macCheckBox.SetChecked(true)
	fmt.Println(macCheckBox.Render())

	// 数据库工厂演示
	fmt.Println("\n数据库抽象工厂演示:")
	dbProducer := &DatabaseProducer{}

	// 使用MySQL
	mysqlFactory := dbProducer.GetFactory(MySQL)
	mysqlConn := mysqlFactory.CreateConnection()
	mysqlCmd := mysqlFactory.CreateCommand()
	mysqlTx := mysqlFactory.CreateTransaction()

	mysqlConn.Connect()
	mysqlTx.Begin()
	mysqlCmd.Execute("SELECT * FROM users")
	mysqlTx.Commit()
	fmt.Println(mysqlConn.GetStatus())

	// 使用PostgreSQL
	pgFactory := dbProducer.GetFactory(PostgreSQL)
	pgConn := pgFactory.CreateConnection()
	pgCmd := pgFactory.CreateCommand()
	pgTx := pgFactory.CreateTransaction()

	pgConn.Connect()
	pgTx.Begin()
	pgCmd.Execute("SELECT * FROM products")
	pgTx.Commit()
	fmt.Println(pgConn.GetStatus())

	// 游戏装备工厂演示
	fmt.Println("\n游戏装备工厂演示:")

	// 战士装备
	warriorFactory := &WarriorEquipmentFactory{}
	warriorWeapon := warriorFactory.CreateWeapon()
	warriorArmor := warriorFactory.CreateArmor()
	warriorAccessory := warriorFactory.CreateAccessory()

	fmt.Printf("战士装备:\n")
	fmt.Printf("武器: %s (伤害: %d)\n", warriorWeapon.GetName(), warriorWeapon.GetDamage())
	fmt.Printf("护甲: %s (防御: %d)\n", warriorArmor.GetName(), warriorArmor.GetDefense())
	fmt.Printf("饰品: %s (%s)\n", warriorAccessory.GetName(), warriorAccessory.GetEffect())

	// 法师装备
	mageFactory := &MageEquipmentFactory{}
	mageWeapon := mageFactory.CreateWeapon()
	mageArmor := mageFactory.CreateArmor()
	mageAccessory := mageFactory.CreateAccessory()

	fmt.Printf("\n法师装备:\n")
	fmt.Printf("武器: %s (伤害: %d)\n", mageWeapon.GetName(), mageWeapon.GetDamage())
	fmt.Printf("护甲: %s (防御: %d)\n", mageArmor.GetName(), mageArmor.GetDefense())
	fmt.Printf("饰品: %s (%s)\n", mageAccessory.GetName(), mageAccessory.GetEffect())
}
