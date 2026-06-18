# Migrations removed

Database migrations are centralized in **pramool-core**:

```bash
cd ../pramool-core
go run . migrate --db all
```

See `pramool-core/migrations/README.md`.
