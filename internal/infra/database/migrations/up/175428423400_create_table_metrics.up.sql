BEGIN;
CREATE TABLE IF NOT EXISTS metrics (
    id int not null primary key auto_increment,
    name varchar(100) not null,
    registered_number bigint not null,
    state_inscription varchar(20) not null,
    reference int not null,
    company_name varchar(100) not null,
    cost_price decimal(10,2) not null,
    final_price decimal(10,2) not null,
    created_at DATETIME default NOW() null,
    updated_at DATETIME null,
    deleted_at DATETIME null
);
COMMIT;