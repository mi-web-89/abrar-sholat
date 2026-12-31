package models

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"
)

func parseModelSchema(t *testing.T, model any) *schema.Schema {
	t.Helper()

	parsed, err := schema.Parse(model, &sync.Map{}, schema.NamingStrategy{})
	require.NoError(t, err)
	return parsed
}

func indexNames(s *schema.Schema) map[string]bool {
	names := make(map[string]bool)
	for _, idx := range s.ParseIndexes() {
		names[idx.Name] = true
	}
	return names
}

func TestUserPrayerLocationColumns(t *testing.T) {
	s := parseModelSchema(t, &User{})

	require.Contains(t, s.FieldsByDBName, "prayer_province")
	require.Contains(t, s.FieldsByDBName, "prayer_city")
	require.False(t, s.FieldsByDBName["prayer_province"].NotNull)
	require.False(t, s.FieldsByDBName["prayer_city"].NotNull)
}

func TestChildSchema(t *testing.T) {
	s := parseModelSchema(t, &Child{})

	require.Equal(t, "children", s.Table)
	require.Contains(t, s.FieldsByDBName, "deleted_at")

	checks := s.ParseCheckConstraints()
	require.Contains(t, checks, "chk_children_gender")

	idx := indexNames(s)
	require.True(t, idx["idx_children_user_id"])
	require.True(t, idx["idx_children_deleted_at"])
}

func TestPrayerRecordSchemaConstraints(t *testing.T) {
	s := parseModelSchema(t, &PrayerRecord{})

	require.Equal(t, "prayer_records", s.Table)

	checks := s.ParseCheckConstraints()
	require.Contains(t, checks, "chk_prayer_records_prayer")
	require.Contains(t, checks, "chk_prayer_records_status")
	require.Contains(t, checks, "chk_prayer_records_reason")
	require.Contains(t, checks, "chk_prayer_records_qada_status")
	require.Contains(t, checks, "chk_prayer_records_state")
	require.Contains(t, checks["chk_prayer_records_state"].Constraint, `qada_date >= "date"`)

	idx := indexNames(s)
	require.True(t, idx["uq_prayer_records_child_date_prayer"])
	require.True(t, idx["idx_prayer_records_child_date"])
	require.True(t, idx["idx_prayer_records_child_id"])
}

func TestChildBadgeSchemaConstraints(t *testing.T) {
	s := parseModelSchema(t, &ChildBadge{})

	require.Equal(t, "child_badges", s.Table)

	checks := s.ParseCheckConstraints()
	require.Contains(t, checks, "chk_child_badges_code")

	idx := indexNames(s)
	require.True(t, idx["uq_child_badges_child_code"])
	require.True(t, idx["idx_child_badges_child_id"])
}

func TestPrayerScheduleDaySchemaConstraints(t *testing.T) {
	s := parseModelSchema(t, &PrayerScheduleDay{})

	require.Equal(t, "prayer_schedule_days", s.Table)
	require.True(t, indexNames(s)["uq_prayer_schedule_days_location_date"])
}
