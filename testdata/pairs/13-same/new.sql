-- the same schema written another way
create table "THING" (
    "ID"    integer not null,
    "NAME"  varchar ( 80 ) default ('x') not null,
    "OWNER" integer,
    "N"     integer default 1.0,
    primary key ("ID"),
    constraint other_name check ( ( "N" > 0 ) ),
    foreign key ("OWNER") references thing
);
create unique index thing_name on thing (name);
create index THING_OWNER on thing (owner asc);
