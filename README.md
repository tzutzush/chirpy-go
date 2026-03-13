# Chirpy

Very rudimentary implementation of a Twitter clone based on [boot.dev's course](https://www.boot.dev/courses/learn-http-servers-golang).
It works on MacOS or Linux.

## Setup
### Requirements
1. `Go` version >1.22
2. `psql` (PostgreSQL) version >16.11, you need to start the services:
   
   MacOS: `brew services start postgresql@16`
   
   Linux: `sudo service postgresql start`
4. `goose` version >3.26.0
5. `.env` file locally.

### Create a database
1. Enter the psql shell:
   
    Mac: `psql postgres`.
   
    Linux: `sudo -u postgres psql`.
2. Create a database: `CREATE DATABASE <name>;`.
3. Connect to the new database `\c <name>`.
4. On Linux you have to set the password `ALTER USER postgres WITH PASSWORD 'postgres';`.
5. Check database with query `SELECT version();` should get back a response.
6. Navigate to `./sql/schema` and run `goose postgres "postgres://<username>:@localhost:5432/<database-name>?sslmode=disable" up` to fill database with necessary tables.

### Environment variables
Your `.env` file should contain the following variables.

DB_URL="postgres://<username>:@localhost:5432/<database-name>?sslmode=disable"

PLATFORM="dev"

SECRET= use `openssl rand -base64 64` to generate a random secret and paste it here

POLKA_KEY="f271c81ff7084ee5b99a5091b42d486e" // This can stay as it is as that is only presentational
