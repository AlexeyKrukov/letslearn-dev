#!/usr/bin/env python3

import argparse
from email.utils import parseaddr
import getpass
import os
import secrets
import sys

from argon2.low_level import Type, hash_secret
import psycopg
from psycopg.errors import UniqueViolation

PASSWORD_MIN_LENGTH = 12
ARGON2_MEMORY_KIB = 64 * 1024
ARGON2_ITERATIONS = 3
ARGON2_PARALLELISM = 2
ARGON2_SALT_LENGTH = 16
ARGON2_HASH_LENGTH = 32


def normalize_email(value):
    email = value.strip().lower()
    at = email.rfind("@")
    dot = email.rfind(".")
    if (
        len(email) > 254
        or parseaddr(email)[1] != email
        or at <= 0
        or dot < at + 2
        or dot == len(email) - 1
    ):
        raise ValueError("Укажите корректный email.")
    return email


def password_hash(password):
    return hash_secret(
        secret=password.encode("utf-8"),
        salt=secrets.token_bytes(ARGON2_SALT_LENGTH),
        time_cost=ARGON2_ITERATIONS,
        memory_cost=ARGON2_MEMORY_KIB,
        parallelism=ARGON2_PARALLELISM,
        hash_len=ARGON2_HASH_LENGTH,
        type=Type.ID,
    ).decode("ascii")


def create_user(email, password):
    connection_kwargs = {
        "host": os.getenv("DB_HOST", "127.0.0.1"),
        "port": int(os.getenv("DB_PORT", "5432")),
        "dbname": os.getenv("DB_NAME", "letslearn"),
        "user": os.getenv("DB_USER", "letslearn"),
        "password": os.environ["DB_PASSWORD"],
        "connect_timeout": 10,
    }
    with psycopg.connect(**connection_kwargs) as connection:
        with connection.cursor() as cursor:
            cursor.execute(
                "SELECT 1 FROM users WHERE email = %s AND is_deleted = FALSE",
                (email,),
            )
            if cursor.fetchone() is not None:
                raise ValueError("Пользователь с таким активным email уже существует.")

            cursor.execute(
                """
                INSERT INTO users (email, password_hash, is_deleted)
                VALUES (%s, %s, FALSE)
                RETURNING id
                """,
                (email, password_hash(password)),
            )
            return cursor.fetchone()[0]


def main():
    parser = argparse.ArgumentParser(description="Создание пользователя letslearn")
    parser.add_argument("--email", required=True)
    args = parser.parse_args()

    try:
        email = normalize_email(args.email)
        password = getpass.getpass("Пароль: ")
        confirmation = getpass.getpass("Повторите пароль: ")
        if len(password) < PASSWORD_MIN_LENGTH:
            raise ValueError("Пароль должен содержать не менее 12 символов.")
        if password != confirmation:
            raise ValueError("Пароли не совпадают.")
        if "DB_PASSWORD" not in os.environ:
            raise ValueError("Задайте DB_PASSWORD для подключения к PostgreSQL.")

        user_id = create_user(email, password)
        print(f"Пользователь {email} создан с ID {user_id}.")
    except (ValueError, UniqueViolation) as error:
        print(f"Ошибка: {error}", file=sys.stderr)
        return 1
    except psycopg.Error as error:
        print(f"Ошибка PostgreSQL: {error}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        print("\nСоздание пользователя отменено.", file=sys.stderr)
        return 130
    return 0


if __name__ == "__main__":
    sys.exit(main())
