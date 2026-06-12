
create extension if not exists "pgcrypto";

create table if not exists users (
    user_id serial primary key,
    uuid uuid default gen_random_uuid() not null,
    name varchar(50) not null,
    email varchar(100) unique not null,
    created_at TIMESTAMP not null default now()
);