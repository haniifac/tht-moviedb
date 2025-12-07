CREATE TABLE "sessions" (
    "id" uuid NOT NULL PRIMARY KEY,
    "email" VARCHAR NOT NULL,
    "refresh_token" VARCHAR NOT NULL,
    "ip_address" VARCHAR NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT (now()),
    "expires_at" TIMESTAMPTZ NOT NULL,
    "is_blocked" BOOLEAN NOT NULL DEFAULT false
);

-- Create foreign key for name to users table
ALTER TABLE "sessions" ADD CONSTRAINT "sessions_email_fk" FOREIGN KEY ("email") REFERENCES "users" ("email");