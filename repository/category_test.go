package repository

import "testing"

func TestReassignCategoryTags(t *testing.T) {
	const fallback = DefaultCategoryName

	tests := []struct {
		raw, removed, want string
	}{
		{"เกมคอนโซล|แฟชั่น", "เกมคอนโซล", "แฟชั่น|อื่นๆ"},
		{"เกมคอนโซล", "เกมคอนโซล", "อื่นๆ"},
		{"อื่นๆ|แฟชั่น", "แฟชั่น", "อื่นๆ"},
		{"แฟชั่น", "แฟชั่น", "อื่นๆ"},
		{"เกมคอนโซล|เกมคอนโซล|แฟชั่น", "เกมคอนโซล", "แฟชั่น|อื่นๆ"},
		{"แฟชั่น|ของสะสม", "เครื่องใช้ไฟฟ้า", "แฟชั่น|ของสะสม"},
	}
	for _, tc := range tests {
		got := reassignCategoryTags(tc.raw, tc.removed, fallback)
		if got != tc.want {
			t.Errorf("reassignCategoryTags(%q, %q) = %q, want %q", tc.raw, tc.removed, got, tc.want)
		}
	}
}
