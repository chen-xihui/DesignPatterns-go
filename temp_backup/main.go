package main

import (
	"fmt"
)

// ================ 综合示例：游戏角色系统 ================

// ================ 角色和物品结构 ================

// 角色类型
type CharacterType int

const (
	Warrior CharacterType = iota
	Mage
	Archer
)

// 角色属性
type Attributes struct {
	Strength     int
	Agility      int
	Intelligence int
	Health       int
}

// 装备槽位
type EquipmentSlot int

const (
	Weapon EquipmentSlot = iota
	Armor
	Accessory
)

// 游戏物品接口
type GameItem interface {
	GetName() string
	GetRarity() string
	GetLevel() int
}

// 游戏武器
type MainGameWeapon struct {
	Name          string
	Damage        int
	Rarity        string
	RequiredLevel int
}

func (w *MainGameWeapon) GetName() string {
	return w.Name
}

func (w *MainGameWeapon) GetDamage() int {
	return w.Damage
}

func (w *MainGameWeapon) GetRarity() string {
	return w.Rarity
}

func (w *MainGameWeapon) GetLevel() int {
	return w.RequiredLevel
}

func (w *MainGameWeapon) Accept(visitor EquipmentVisitor) {
	visitor.VisitGameWeapon(w)
}

// 游戏防具
type MainGameArmor struct {
	Name          string
	Defense       int
	Rarity        string
	RequiredLevel int
}

func (a *MainGameArmor) GetName() string {
	return a.Name
}

func (a *MainGameArmor) GetRarity() string {
	return a.Rarity
}

func (a *MainGameArmor) GetLevel() int {
	return a.RequiredLevel
}

func (a *MainGameArmor) Accept(visitor EquipmentVisitor) {
	visitor.VisitGameArmor(a)
}

// 游戏饰品
type MainGameAccessory struct {
	Name          string
	Effect        string
	Rarity        string
	RequiredLevel int
}

func (ac *MainGameAccessory) GetName() string {
	return ac.Name
}

func (ac *MainGameAccessory) GetRarity() string {
	return ac.Rarity
}

func (ac *MainGameAccessory) GetLevel() int {
	return ac.RequiredLevel
}

func (ac *MainGameAccessory) Accept(visitor EquipmentVisitor) {
	visitor.VisitGameAccessory(ac)
}

// 角色
type MainCharacter struct {
	Name       string
	Type       CharacterType
	Attributes Attributes
	Equipment  map[EquipmentSlot]AcceptableItem
}

// ================ 策略模式示例 ================

// 属性分配策略接口
type AttributeAllocationStrategy interface {
	AllocateAttributes(characterType CharacterType) Attributes
	Name() string
}

// 高力量分配策略
type HighStrengthStrategy struct{}

func (h *HighStrengthStrategy) AllocateAttributes(characterType CharacterType) Attributes {
	switch characterType {
	case Warrior:
		return Attributes{
			Strength:     15,
			Agility:      10,
			Intelligence: 5,
			Health:       100,
		}
	case Mage:
		return Attributes{
			Strength:     5,
			Agility:      10,
			Intelligence: 15,
			Health:       80,
		}
	case Archer:
		return Attributes{
			Strength:     10,
			Agility:      15,
			Intelligence: 5,
			Health:       90,
		}
	default:
		return Attributes{
			Strength:     10,
			Agility:      10,
			Intelligence: 10,
			Health:       100,
		}
	}
}

func (h *HighStrengthStrategy) Name() string {
	return "高力量分配"
}

// 均衡分配策略
type BalancedStrategy struct{}

func (b *BalancedStrategy) AllocateAttributes(characterType CharacterType) Attributes {
	return Attributes{
		Strength:     10,
		Agility:      10,
		Intelligence: 10,
		Health:       100,
	}
}

func (b *BalancedStrategy) Name() string {
	return "均衡分配"
}

// 高敏捷分配策略
type HighAgilityStrategy struct{}

func (h *HighAgilityStrategy) AllocateAttributes(characterType CharacterType) Attributes {
	switch characterType {
	case Warrior:
		return Attributes{
			Strength:     10,
			Agility:      15,
			Intelligence: 5,
			Health:       100,
		}
	case Mage:
		return Attributes{
			Strength:     5,
			Agility:      10,
			Intelligence: 15,
			Health:       80,
		}
	case Archer:
		return Attributes{
			Strength:     5,
			Agility:      15,
			Intelligence: 10,
			Health:       90,
		}
	default:
		return Attributes{
			Strength:     10,
			Agility:      10,
			Intelligence: 10,
			Health:       100,
		}
	}
}

func (h *HighAgilityStrategy) Name() string {
	return "高敏捷分配"
}

// 角色创建器（使用策略模式）
type GameCharacterCreator struct {
	AttributeStrategy AttributeAllocationStrategy
}

func (c *GameCharacterCreator) SetStrategy(strategy AttributeAllocationStrategy) {
	c.AttributeStrategy = strategy
}

func (c *GameCharacterCreator) CreateCharacter(name string, characterType CharacterType) *MainCharacter {
	attributes := c.AttributeStrategy.AllocateAttributes(characterType)
	return &MainCharacter{
		Name:       name,
		Type:       characterType,
		Attributes: attributes,
		Equipment:  make(map[EquipmentSlot]AcceptableItem),
	}
}

// ================ 模板方法模式示例 ================

// 任务模板接口
type QuestTemplate interface {
	InitializeQuest() string
	PerformMainObjective() string
	HandleComplications() string
	CompleteQuest() string
}

// 任务描述
type Quest struct {
	Name        string
	Description string
	Difficulty  int
}

// 模板方法
func ProcessQuest(template QuestTemplate) {
	fmt.Printf("=== %s ===\n", template.InitializeQuest())
	fmt.Println(template.PerformMainObjective())
	fmt.Println(template.HandleComplications())
	fmt.Println(template.CompleteQuest())
	fmt.Println()
}

// 战斗任务
type CombatQuest struct {
	Quest
	EnemyName string
}

func (c *CombatQuest) InitializeQuest() string {
	return fmt.Sprintf("任务开始: %s - 击败 %s", c.Name, c.EnemyName)
}

func (c *CombatQuest) PerformMainObjective() string {
	return fmt.Sprintf("与 %s 展开战斗", c.EnemyName)
}

func (c *CombatQuest) HandleComplications() string {
	return "敌人召唤了援军"
}

func (c *CombatQuest) CompleteQuest() string {
	return fmt.Sprintf("成功击败 %s, 获得奖励!", c.EnemyName)
}

// 收集任务
type CollectionQuest struct {
	Quest
	ItemName string
	Count    int
}

func (c *CollectionQuest) InitializeQuest() string {
	return fmt.Sprintf("任务开始: %s - 收集 %d 个 %s", c.Name, c.Count, c.ItemName)
}

func (c *CollectionQuest) PerformMainObjective() string {
	return fmt.Sprintf("在野外寻找 %s", c.ItemName)
}

func (c *CollectionQuest) HandleComplications() string {
	return "遭遇了天气变化，降低了收集效率"
}

func (c *CollectionQuest) CompleteQuest() string {
	return fmt.Sprintf("收集完成, 获得奖励!")
}

// ================ 访问者模式示例 ================

// 访问者接口 - 装备评估
type EquipmentVisitor interface {
	VisitGameWeapon(weapon *MainGameWeapon)
	VisitGameArmor(armor *MainGameArmor)
	VisitGameAccessory(accessory *MainGameAccessory)
	GetReport() string
}

// 战斗力评估访问者
type CombatPowerVisitor struct {
	TotalPower int
}

func (c *CombatPowerVisitor) VisitGameWeapon(weapon *MainGameWeapon) {
	c.TotalPower += weapon.Damage
	fmt.Printf("武器 %s: 战斗力 +%d\n", weapon.Name, weapon.Damage)
}

func (c *CombatPowerVisitor) VisitGameArmor(armor *MainGameArmor) {
	c.TotalPower += armor.Defense
	fmt.Printf("防具 %s: 战斗力 +%d\n", armor.Name, armor.Defense)
}

func (c *CombatPowerVisitor) VisitGameAccessory(accessory *MainGameAccessory) {
	// 饰品通常提供特殊效果，假设每个饰品增加5点战斗力
	c.TotalPower += 5
	fmt.Printf("饰品 %s: 战斗力 +5\n", accessory.Name)
}

func (c *CombatPowerVisitor) GetReport() string {
	return fmt.Sprintf("总战斗力: %d", c.TotalPower)
}

// 稀有度统计访问者
type RarityStatsVisitor struct {
	RarityCounts map[string]int
}

func (r *RarityStatsVisitor) VisitGameWeapon(weapon *MainGameWeapon) {
	r.RarityCounts[weapon.Rarity]++
	fmt.Printf("武器 %s: 稀有度 %s\n", weapon.Name, weapon.Rarity)
}

func (r *RarityStatsVisitor) VisitGameArmor(armor *MainGameArmor) {
	r.RarityCounts[armor.Rarity]++
	fmt.Printf("防具 %s: 稀有度 %s\n", armor.Name, armor.Rarity)
}

func (r *RarityStatsVisitor) VisitGameAccessory(accessory *MainGameAccessory) {
	r.RarityCounts[accessory.Rarity]++
	fmt.Printf("饰品 %s: 稀有度 %s\n", accessory.Name, accessory.Rarity)
}

func (r *RarityStatsVisitor) GetReport() string {
	return fmt.Sprintf("稀有度统计: %v", r.RarityCounts)
}

// 可接受访问的物品
type AcceptableItem interface {
	Accept(visitor EquipmentVisitor)
}

// ================ 主函数 ================

func main() {
	fmt.Println("=== 游戏角色系统设计模式示例 ===")

	// ================ 策略模式示例 ================
	fmt.Println("1. 策略模式 - 属性分配策略")
	fmt.Println("-----------------------------")

	creator := &GameCharacterCreator{}

	// 使用高力量分配策略创建战士
	creator.SetStrategy(&HighStrengthStrategy{})
	warrior := creator.CreateCharacter("阿尔法", Warrior)
	fmt.Printf("角色: %s, 类型: 战士\n", warrior.Name)
	fmt.Printf("属性: 力量=%d, 敏捷=%d, 智力=%d, 生命值=%d\n\n",
		warrior.Attributes.Strength, warrior.Attributes.Agility,
		warrior.Attributes.Intelligence, warrior.Attributes.Health)

	// 切换到均衡分配策略创建法师
	creator.SetStrategy(&BalancedStrategy{})
	mage := creator.CreateCharacter("贝塔", Mage)
	fmt.Printf("角色: %s, 类型: 法师\n", mage.Name)
	fmt.Printf("属性: 力量=%d, 敏捷=%d, 智力=%d, 生命值=%d\n\n",
		mage.Attributes.Strength, mage.Attributes.Agility,
		mage.Attributes.Intelligence, mage.Attributes.Health)

	// ================ 模板方法模式示例 ================
	fmt.Println("2. 模板方法模式 - 任务执行")
	fmt.Println("-----------------------------")

	// 创建战斗任务
	combatQuest := &CombatQuest{
		Quest: Quest{
			Name:        "森林巨兽",
			Description: "击败森林深处的巨兽",
			Difficulty:  5,
		},
		EnemyName: "森林巨兽",
	}

	ProcessQuest(combatQuest)

	// 创建收集任务
	collectionQuest := &CollectionQuest{
		Quest: Quest{
			Name:        "草药收集",
			Description: "收集治疗草药",
			Difficulty:  2,
		},
		ItemName: "治疗草",
		Count:    10,
	}

	ProcessQuest(collectionQuest)

	// ================ 访问者模式示例 ================
	fmt.Println("3. 访问者模式 - 装备评估")
	fmt.Println("-----------------------------")

	// 创建装备
	equipment := []AcceptableItem{
		&MainGameWeapon{Name: "铁剑", Damage: 20, Rarity: "普通", RequiredLevel: 1},
		&MainGameWeapon{Name: "魔法杖", Damage: 15, Rarity: "稀有", RequiredLevel: 3},
		&MainGameArmor{Name: "皮甲", Defense: 10, Rarity: "普通", RequiredLevel: 1},
		&MainGameArmor{Name: "锁甲", Defense: 25, Rarity: "精良", RequiredLevel: 5},
		&MainGameAccessory{Name: "力量戒指", Effect: "增加力量", Rarity: "稀有", RequiredLevel: 2},
		&MainGameAccessory{Name: "敏捷之靴", Effect: "增加敏捷", Rarity: "精良", RequiredLevel: 4},
	}

	// 战斗力评估访问者
	combatVisitor := &CombatPowerVisitor{}
	fmt.Println("战斗力评估:")
	for _, item := range equipment {
		item.Accept(combatVisitor)
	}
	fmt.Println(combatVisitor.GetReport())
	fmt.Println()

	// 稀有度统计访问者
	rarityVisitor := &RarityStatsVisitor{RarityCounts: make(map[string]int)}
	fmt.Println("稀有度统计:")
	for _, item := range equipment {
		item.Accept(rarityVisitor)
	}
	fmt.Println(rarityVisitor.GetReport())
	fmt.Println()

	// ================ 综合示例 ================
	fmt.Println("4. 综合示例 - 使用所有模式")
	fmt.Println("-----------------------------")

	// 创建一个弓箭手，使用高敏捷策略
	creator.SetStrategy(&HighAgilityStrategy{})
	archer := creator.CreateCharacter("伽马", Archer)

	// 给弓箭手装备物品
	archer.Equipment[Weapon] = &MainGameWeapon{Name: "短弓", Damage: 18, Rarity: "普通", RequiredLevel: 1}
	archer.Equipment[Armor] = &MainGameArmor{Name: "布甲", Defense: 8, Rarity: "普通", RequiredLevel: 1}
	archer.Equipment[Accessory] = &MainGameAccessory{Name: "精准之箭", Effect: "增加命中率", Rarity: "稀有", RequiredLevel: 2}

	fmt.Printf("角色: %s, 类型: 弓箭手\n", archer.Name)
	fmt.Printf("属性: 力量=%d, 敏捷=%d, 智力=%d, 生命值=%d\n",
		archer.Attributes.Strength, archer.Attributes.Agility,
		archer.Attributes.Intelligence, archer.Attributes.Health)

	// 使用访问者评估装备
	archerCombatVisitor := &CombatPowerVisitor{}
	fmt.Println("装备评估:")
	for _, item := range archer.Equipment {
		if item != nil {
			item.Accept(archerCombatVisitor)
		}
	}
	fmt.Println(archerCombatVisitor.GetReport())
	fmt.Println()

	// 为弓箭手分配战斗任务
	archerQuest := &CombatQuest{
		Quest: Quest{
			Name:        "狩猎巨鹰",
			Description: "狩猎威胁村庄的巨鹰",
			Difficulty:  4,
		},
		EnemyName: "巨鹰",
	}

	fmt.Println("执行任务:")
	ProcessQuest(archerQuest)

	fmt.Println("=== 示例结束 ===")
}
