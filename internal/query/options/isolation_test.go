package options

import (
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/ydb-platform/ydb-go-sdk/v3/internal/tx"
)

func TestIsolationReuse(t *testing.T) {
	for _, level := range []Isolation{
		SerializableRW, StrictSerializableRW, SnapshotRO, SnapshotRW,
		OnlineRO, OnlineROWithInconsistentReads, StaleRO,
	} {
		settings := level.TxSettings()
		expected := settings.ToYdbQuerySettings()
		settings[0] = nil

		execute := ExecuteSettings(level).TxControl()
		require.True(t, proto.Equal(expected, execute.GetBeginTx()), "isolation %d", level)
		next := ParseDoTxOpts(nil, level).TxSettings()
		require.True(t, proto.Equal(expected, next), "isolation %d", level)
	}
}

func TestUnknownIsolation(t *testing.T) {
	require.PanicsWithValue(t, "unknown transaction isolation", func() {
		Isolation(-1).TxSettings()
	})
}

func TestDefaultDoTxIsolation(t *testing.T) {
	require.NotNil(t, ParseDoTxOpts(nil).TxSettings().GetSerializableReadWrite())
	require.Nil(t, ParseDoTxOpts(nil, WithTxSettings(nil)).TxSettings().GetTxMode())
}

func TestIsolationConflict(t *testing.T) {
	control := WithTxControl(tx.NewControl(tx.WithTxID("active")))
	require.False(t, ExecuteSettings(control).HasIsolation())
	require.False(t, ExecuteSettings(SnapshotRO).HasIsolationConflict())
	require.True(t, ExecuteSettings(control, SnapshotRO).HasIsolationConflict())
	require.True(t, ExecuteSettings(SnapshotRO, control).HasIsolationConflict())
	require.True(t, ParseDoTxOpts(nil, SnapshotRO, WithTxSettings(nil)).HasIsolationConflict())
}

func TestExecuteSettingsLabelAfterIsolationConflict(t *testing.T) {
	settings := ExecuteSettings(SnapshotRO, SerializableRW, WithLabel("conflict"))
	require.True(t, settings.HasIsolationConflict())
	require.Equal(t, "conflict", settings.Label())
}

func TestRepeatedTxControlWithCommit(t *testing.T) {
	control := tx.NewControl(tx.WithTxID("active"))
	other := WithTxControl(tx.NewControl(tx.WithTxID("active")))
	require.False(t, ExecuteSettings(WithCommit(), WithTxControl(control), other).TxControl().GetCommitTx())
	require.True(t, ExecuteSettings(WithTxControl(control), other, WithCommit()).TxControl().GetCommitTx())

	settings := ExecuteSettings(WithTxControl(control), WithCommit(), other)
	require.False(t, settings.HasIsolationConflict())
	require.Equal(t, "active", settings.TxControl().GetTxId())
	require.True(t, settings.TxControl().GetCommitTx())
	require.False(t, control.Commit())

	committed := WithTxControl(tx.NewControl(tx.WithTxID("active"), tx.CommitTx()))
	require.True(t, ExecuteSettings(WithTxControl(control), WithCommit(), committed).HasIsolationConflict())
}
