package main

import (
	"fmt"
	"os"
)

func runMigrateCommand() error {
	fmt.Fprintln(os.Stderr, "migrations moved to pramool-core — run:")
	fmt.Fprintln(os.Stderr, "  cd ../pramool-core && go run . migrate --db all")
	return fmt.Errorf("use pramool-core migrate")
}

func runRollbackCommand() error {
	fmt.Fprintln(os.Stderr, "migrations moved to pramool-core — run:")
	fmt.Fprintln(os.Stderr, "  cd ../pramool-core && go run . rollback --db all")
	return fmt.Errorf("use pramool-core rollback")
}
