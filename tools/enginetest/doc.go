// Package enginetest proves the library on real engines: a schema read back from a database equals the script
// the database was made from, and a generated script turns the old schema into the new one with the data in
// place. SQLite runs always (a driver in pure Go); MySQL and PostgreSQL run only when asked, see README.md.
package enginetest
