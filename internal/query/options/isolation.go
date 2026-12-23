package options

import (
	"github.com/ydb-platform/ydb-go-genproto/protos/Ydb_Query"

	"github.com/ydb-platform/ydb-go-sdk/v3/internal/tx"
)

type Isolation int

const (
	SerializableRW Isolation = iota
	StrictSerializableRW
	SnapshotRO
	SnapshotRW
	OnlineRO
	OnlineROWithInconsistentReads
	StaleRO
)

// TxSettings returns the transaction settings for Session.Begin.
func (iso Isolation) TxSettings() tx.Settings {
	return tx.NewSettings(iso.mode())
}

func (iso Isolation) mode() tx.SettingsOption {
	switch iso {
	case SerializableRW:
		return tx.WithSerializableReadWrite()
	case StrictSerializableRW:
		return tx.WithStrictSerializableReadWrite()
	case SnapshotRO:
		return tx.WithSnapshotReadOnly()
	case SnapshotRW:
		return tx.WithSnapshotReadWrite()
	case OnlineRO:
		return tx.WithOnlineReadOnly()
	case OnlineROWithInconsistentReads:
		return tx.WithOnlineReadOnly(tx.WithInconsistentReads())
	case StaleRO:
		return tx.WithStaleReadOnly()
	default:
		panic("unknown transaction isolation")
	}
}

func builtInQuerySettings(mode tx.SettingsOption) *Ydb_Query.TransactionSettings {
	settings := &Ydb_Query.TransactionSettings{}
	mode.ApplyQueryTxSettingsOption(settings)

	return settings
}

func (iso Isolation) applyExecuteOption(s *executeSettings) {
	s.hasIsolation = true
	s.setTxControl(&Ydb_Query.TransactionControl{
		TxSelector: &Ydb_Query.TransactionControl_BeginTx{BeginTx: builtInQuerySettings(iso.mode())},
		CommitTx:   true,
	})
}

func (iso Isolation) applyDoTxOption(s *doTxSettings) {
	s.setTxSettings(builtInQuerySettings(iso.mode()))
}
