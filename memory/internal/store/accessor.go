package store

import "database/sql"

// DB returns the underlying *sql.DB so other packages (for example portable) can
// run their own read-only/transactional queries without depending on the store's
// ad-hoc methods or exported migrations.
func (s *Store) DB() *sql.DB { return s.db }
