package schema

import (
	"strings"
	"testing"

	"github.com/kazemmdev/gok/db"
)

func postsBlueprint() *Blueprint {
	b := &Blueprint{table: "posts", create: true}
	b.ID()
	b.UUID("uuid").Unique()
	b.String("title")
	b.Text("body").Nullable()
	b.Boolean("published").Default(false)
	b.Decimal("price", 8, 2).Default(0)
	b.ForeignID("user_id").Constrained().CascadeOnDelete()
	b.Timestamps()
	b.Index("title", "published")
	return b
}

func TestCompileCreateSQLite(t *testing.T) {
	got := strings.Join(CompileCreate(postsBlueprint(), db.SQLite), ";\n")
	want := `create table "posts" ("id" integer primary key autoincrement not null, "uuid" varchar(36) not null, "title" varchar(255) not null, "body" text null, "published" tinyint(1) not null default 0, "price" numeric(8, 2) not null default 0, "user_id" integer not null, "created_at" datetime null, "updated_at" datetime null, foreign key ("user_id") references "users" ("id") on delete cascade);
create unique index "posts_uuid_unique" on "posts" ("uuid");
create index "posts_title_published_index" on "posts" ("title", "published")`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCompileCreateMySQL(t *testing.T) {
	got := strings.Join(CompileCreate(postsBlueprint(), db.MySQL), ";\n")
	want := "create table `posts` (`id` bigint unsigned not null auto_increment primary key, `uuid` char(36) not null, `title` varchar(255) not null, `body` text null, `published` tinyint(1) not null default 0, `price` decimal(8, 2) not null default 0, `user_id` bigint unsigned not null, `created_at` datetime null, `updated_at` datetime null, constraint `posts_user_id_foreign` foreign key (`user_id`) references `users` (`id`) on delete cascade) default character set utf8mb4 collate 'utf8mb4_unicode_ci' engine = InnoDB;\n" +
		"create unique index `posts_uuid_unique` on `posts` (`uuid`);\n" +
		"create index `posts_title_published_index` on `posts` (`title`, `published`)"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCompileAlter(t *testing.T) {
	b := &Blueprint{table: "posts"}
	b.String("slug").Nullable().Unique()
	b.ForeignID("category_id").Nullable().Constrained().NullOnDelete()
	b.DropColumn("body")
	b.RenameColumn("title", "headline")

	sqlite := CompileAlter(b, db.SQLite)
	wantSQLite := []string{
		`alter table "posts" add column "slug" varchar(255) null`,
		`alter table "posts" add column "category_id" integer null references "categories" ("id") on delete set null`,
		`create unique index "posts_slug_unique" on "posts" ("slug")`,
		`alter table "posts" drop column "body"`,
		`alter table "posts" rename column "title" to "headline"`,
	}
	if strings.Join(sqlite, "\n") != strings.Join(wantSQLite, "\n") {
		t.Fatalf("sqlite:\n%s", strings.Join(sqlite, "\n"))
	}

	mysql := CompileAlter(b, db.MySQL)
	if mysql[2] != "alter table `posts` add constraint `posts_category_id_foreign` foreign key (`category_id`) references `categories` (`id`) on delete set null" {
		t.Fatalf("mysql fk: %s", mysql[2])
	}
}

func TestPlural(t *testing.T) {
	for in, want := range map[string]string{"post": "posts", "category": "categories", "box": "boxes", "day": "days", "status": "statuses", "blog_post": "blog_posts"} {
		if got := Plural(in); got != want {
			t.Errorf("Plural(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCompileCreatePostgres(t *testing.T) {
	got := strings.Join(CompileCreate(postsBlueprint(), db.Postgres), ";\n")
	want := `create table "posts" ("id" bigserial primary key not null, "uuid" uuid not null, "title" varchar(255) not null, "body" text null, "published" boolean not null default false, "price" decimal(8, 2) not null default 0, "user_id" bigint not null, "created_at" timestamp(0) without time zone null, "updated_at" timestamp(0) without time zone null, constraint "posts_user_id_foreign" foreign key ("user_id") references "users" ("id") on delete cascade);
create unique index "posts_uuid_unique" on "posts" ("uuid");
create index "posts_title_published_index" on "posts" ("title", "published")`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
