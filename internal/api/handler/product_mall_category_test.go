package handler

import (
	"testing"

	"zhizhang-server/internal/model"
)

func TestCollectCategoryAndDescendantIDs(t *testing.T) {
	db := setupTestDB(t)
	if err := db.AutoMigrate(&model.ProductCategory{}); err != nil {
		t.Fatal(err)
	}
	company, _, _, _ := seedTenant(t, db)

	create := func(parentID uint, name string) model.ProductCategory {
		t.Helper()
		cat := model.ProductCategory{
			BaseModelWithCompany: model.BaseModelWithCompany{CompanyID: company.ID},
			ParentID:             parentID,
			Name:                 name,
			Status:               1,
		}
		if err := db.Create(&cat).Error; err != nil {
			t.Fatal(err)
		}
		return cat
	}

	l1 := create(0, "五金工具类")
	l2 := create(l1.ID, "工具类")
	l3 := create(l2.ID, "钳具")
	l4 := create(l3.ID, "钢丝钳")
	other := create(0, "电缆电线类")
	_ = create(other.ID, "电线")

	ids := collectCategoryAndDescendantIDs(db, company.ID, l1.ID)
	got := map[uint]bool{}
	for _, id := range ids {
		got[id] = true
	}
	for _, id := range []uint{l1.ID, l2.ID, l3.ID, l4.ID} {
		if !got[id] {
			t.Fatalf("missing descendant %d in %v", id, ids)
		}
	}
	if got[other.ID] {
		t.Fatalf("should not include sibling tree, got %v", ids)
	}

	leaf := collectCategoryAndDescendantIDs(db, company.ID, l4.ID)
	if len(leaf) != 1 || leaf[0] != l4.ID {
		t.Fatalf("leaf should be itself, got %v", leaf)
	}

	if collectCategoryAndDescendantIDs(db, company.ID, 0) != nil {
		t.Fatalf("root 0 should be nil")
	}
}
