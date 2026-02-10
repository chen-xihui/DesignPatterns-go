package main

import (
	"math/rand"
	"strings"
	"testing"
)

// ================ 测试策略模式 ================

// 测试属性分配策
func TestAttributeAllocationStrategy(t *testing.T) {
	// 创建游戏角色创建	
	creator := &GameCharacterCreator{}

	// 设置高力量策
	highStrengthStrategy := &HighStrengthStrategy{}
	creator.SetStrategy(highStrengthStrategy)

	// 创建战士角色
	warrior := creator.CreateCharacter("测试战士", Warrior)

	// 验证战士属	
	if warrior.Attributes.Strength != 15 {
		t.Errorf("Expected strength to be 15, got %d", warrior.Attributes.Strength)
	}
	if warrior.Attributes.Health != 100 {
		t.Errorf("Expected health to be 100, got %d", warrior.Attributes.Health)
	}

	// 设置均衡策略
	balancedStrategy := &BalancedStrategy{}
	creator.SetStrategy(balancedStrategy)

	// 创建法师角色
	mage := creator.CreateCharacter("测试法师", Mage)

	// 验证法师属
	if mage.Attributes.Intelligence != 10 {
		t.Errorf("Expected intelligence to be 10, got %d", mage.Attributes.Intelligence)
	}
}

// ================ 测试模板方法模式 ================

// 测试任务执行
func TestQuestProcessing(t *testing.T) {
	// 创建一个战斗任combatQuest := &CombatQuest{
		Quest: Quest{
			Name:        "测试战斗任务",
			Description: "测试描述",
			Difficulty:  3,
		},
		EnemyName: "测试敌人",
	}

	// 创建一个收集任�?	collectionQuest := &CollectionQuest{
		Quest: Quest{
			Name:        "测试收集任务",
			Description: "测试描述",
			Difficulty:  2,
		},
		ItemName: "测试物品",
		Count:    5,
	}

	// 检查战斗任务的方法
	if !strings.Contains(combatQuest.InitializeQuest(), "测试战斗任务") {
		t.Errorf("Combat quest initialization doesn't contain quest name")
	}

	if !strings.Contains(combatQuest.PerformMainObjective(), "测试敌人") {
		t.Errorf("Combat quest objective doesn't contain enemy name")
	}

	// 检查收集任务的方法
	if !strings.Contains(collectionQuest.InitializeQuest(), "测试收集任务") {
		t.Errorf("Collection quest initialization doesn't contain quest name")
	}

	if !strings.Contains(collectionQuest.PerformMainObjective(), "测试物品") {
		t.Errorf("Collection quest objective doesn't contain item name")
	}
}

// ================ 测试访问者模�?================

// 测试装备评估访问�?func TestCombatPowerVisitor(t *testing.T) {
	// 创建访问�?	visitor := &CombatPowerVisitor{}

	// 创建测试装备
	weapon := &GameWeapon{Name: "测试武器", Damage: 20, Rarity: "普�?, RequiredLevel: 1}
	armor := &GameArmor{Name: "测试防具", Defense: 15, Rarity: "普�?, RequiredLevel: 1}
	accessory := &GameAccessory{Name: "测试饰品", Effect: "测试效果", Rarity: "普�?, RequiredLevel: 1}

	// 接受访问
	weapon.Accept(visitor)
	armor.Accept(visitor)
	accessory.Accept(visitor)

	// 验证战斗力计�?	expectedPower := weapon.Damage + armor.Defense + 5 // 饰品默认+5
	if visitor.TotalPower != expectedPower {
		t.Errorf("Expected total power to be %d, got %d", expectedPower, visitor.TotalPower)
	}

	// 验证报告
	report := visitor.GetReport()
	if !strings.Contains(report, "总战斗力") {
		t.Errorf("Report doesn't contain '总战斗力'")
	}
}

// 测试稀有度统计访问�?func TestRarityStatsVisitor(t *testing.T) {
	// 创建访问�?	visitor := &RarityStatsVisitor{
		RarityCounts: make(map[string]int),
	}

	// 创建测试装备
	weapon1 := &GameWeapon{Name: "武器1", Damage: 20, Rarity: "普�?, RequiredLevel: 1}
	weapon2 := &GameWeapon{Name: "武器2", Damage: 25, Rarity: "稀�?, RequiredLevel: 2}
	armor1 := &GameArmor{Name: "防具1", Defense: 15, Rarity: "普�?, RequiredLevel: 1}
	accessory1 := &GameAccessory{Name: "饰品1", Effect: "测试效果", Rarity: "稀�?, RequiredLevel: 2}

	// 接受访问
	weapon1.Accept(visitor)
	weapon2.Accept(visitor)
	armor1.Accept(visitor)
	accessory1.Accept(visitor)

	// 验证稀有度统计
	if visitor.RarityCounts["普�?] != 2 {
		t.Errorf("Expected 2 普�?items, got %d", visitor.RarityCounts["普�?])
	}

	if visitor.RarityCounts["稀�?] != 2 {
		t.Errorf("Expected 2 稀�?items, got %d", visitor.RarityCounts["稀�?])
	}

	// 验证报告
	report := visitor.GetReport()
	if !strings.Contains(report, "稀有度统计") {
		t.Errorf("Report doesn't contain '稀有度统计'")
	}
}

// ================ 综合测试 ================

// 测试角色创建和使�?func TestCharacterCreationAndEquipment(t *testing.T) {
	// 创建游戏角色创建�?	creator := &GameCharacterCreator{}

	// 设置高敏捷策�?	highAgilityStrategy := &HighAgilityStrategy{}
	creator.SetStrategy(highAgilityStrategy)

	// 创建弓箭手角�?	archer := creator.CreateCharacter("测试弓箭�?, Archer)

	// 验证属�?	if archer.Attributes.Agility != 15 {
		t.Errorf("Expected agility to be 15, got %d", archer.Attributes.Agility)
	}

	// 装备物品
	archer.Equipment[Weapon] = &GameWeapon{Name: "测试�?, Damage: 18, Rarity: "普�?, RequiredLevel: 1}
	archer.Equipment[Armor] = &GameArmor{Name: "测试皮甲", Defense: 10, Rarity: "普�?, RequiredLevel: 1}
	archer.Equipment[Accessory] = &GameAccessory{Name: "测试饰品", Effect: "测试效果", Rarity: "普�?, RequiredLevel: 1}

	// 使用访问者评估装�?	visitor := &CombatPowerVisitor{}
	for _, item := range archer.Equipment {
		if item != nil {
			item.Accept(visitor)
		}
	}

	// 验证战斗力计�?	expectedPower := 18 + 10 + 5 // 武器+防具+饰品
	if visitor.TotalPower != expectedPower {
		t.Errorf("Expected total power to be %d, got %d", expectedPower, visitor.TotalPower)
	}
}

// 测试所有模式在一个角色上的综合应�?func TestComprehensiveCharacterExample(t *testing.T) {
	// 设置随机数种子，确保一致�?	rand.Seed(1)

	// 创建游戏角色创建�?	creator := &GameCharacterCreator{}

	// 设置均衡策略
	balancedStrategy := &BalancedStrategy{}
	creator.SetStrategy(balancedStrategy)

	// 创建角色
	character := creator.CreateCharacter("综合测试角色", Warrior)

	// 验证角色属�?	if character.Name != "综合测试角色" {
		t.Errorf("Expected character name to be '综合测试角色', got %s", character.Name)
	}

	if character.Type != Warrior {
		t.Errorf("Expected character type to be Warrior, got %v", character.Type)
	}

	// 装备物品
	character.Equipment[Weapon] = &GameWeapon{Name: "测试�?, Damage: 20, Rarity: "普�?, RequiredLevel: 1}

	// 使用访问者评估装�?	visitor := &CombatPowerVisitor{}
	character.Equipment[Weapon].Accept(visitor)

	// 验证战斗�?	if visitor.TotalPower != 20 {
		t.Errorf("Expected total power to be 20, got %d", visitor.TotalPower)
	}

	// 创建任务
	quest := &CombatQuest{
		Quest: Quest{
			Name:        "综合测试任务",
			Description: "综合测试描述",
			Difficulty:  3,
		},
		EnemyName: "测试敌人",
	}

	// 验证任务名称
	if quest.Name != "综合测试任务" {
		t.Errorf("Expected quest name to be '综合测试任务', got %s", quest.Name)
	}

	if quest.EnemyName != "测试敌人" {
		t.Errorf("Expected enemy name to be '测试敌人', got %s", quest.EnemyName)
	}
}

// 测试属性分配策略名�?func TestAttributeStrategyNames(t *testing.T) {
	highStrengthStrategy := &HighStrengthStrategy{}
	balancedStrategy := &BalancedStrategy{}
	highAgilityStrategy := &HighAgilityStrategy{}

	if highStrengthStrategy.Name() != "高力量分�? {
		t.Errorf("Expected strategy name to be '高力量分�?, got %s", highStrengthStrategy.Name())
	}

	if balancedStrategy.Name() != "均衡分配" {
		t.Errorf("Expected strategy name to be '均衡分配', got %s", balancedStrategy.Name())
	}

	if highAgilityStrategy.Name() != "高敏捷分�? {
		t.Errorf("Expected strategy name to be '高敏捷分�?, got %s", highAgilityStrategy.Name())
	}
}

