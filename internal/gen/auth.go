package gen

import (
	"errors"
	"path/filepath"
)

// MakeAuth generates the user module (register, login, me) and its migration,
// on top of the shared gok/auth package.
func MakeAuth(p *Project, force bool) (*Writer, error) {
	data := map[string]string{"ModulePath": p.Module, "Prefix": p.apiPrefix()}
	dir := filepath.Join("modules", "user")
	var files []file
	for _, f := range []struct{ stub, out string }{
		{"user.model.go", "model.go"},
		{"user.dto.go", "dto.go"},
		{"user.errors.go", "errors.go"},
		{"user.actions.go", "actions.go"},
		{"user.handler.go", "handler.go"},
		{"user.module.go", "module.go"},
		{"user.test.go", "user_test.go"},
	} {
		out, err := Render(p.Root, f.stub, data)
		if err != nil {
			return nil, err
		}
		files = append(files, file{filepath.Join(dir, f.out), out})
	}

	existing, err := filepath.Glob(filepath.Join(p.Root, "database", "migrations", "*_create_users_table.go"))
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 && !force {
		return nil, errors.New("a create_users_table migration already exists (use --force to keep it and write modules/user)")
	}
	migration := ""
	if len(existing) == 0 {
		fields, err := ParseFields([]string{"name:string", "email:string:unique", "password:string"})
		if err != nil {
			return nil, err
		}
		var mf file
		if mf, migration, err = migrationFile(p, "create_users_table", fields, ""); err != nil {
			return nil, err
		}
		files = append(files, mf)
	}

	w := &Writer{Root: p.Root, Force: force}
	if err := commit(w, files); err != nil {
		return nil, err
	}
	if migration != "" {
		if err := register(p, w, "database/migrations/migrations.go", migration, ""); err != nil {
			return w, err
		}
	}
	return w, register(p, w, "modules/modules.go", "user.Module", p.Module+"/modules/user")
}
