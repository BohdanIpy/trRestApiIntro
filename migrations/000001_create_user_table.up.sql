-- Converted from Oracle SQL Developer Data Modeler to PostgreSQL
-- Date: 2025-10-22

-- (1)
CREATE TABLE company (
                         id SERIAL PRIMARY KEY,
                         name VARCHAR(255) NOT NULL UNIQUE
);

-- (2)
CREATE TABLE employee (
                          id SERIAL PRIMARY KEY,
                          name VARCHAR(255) NOT NULL,
                          username VARCHAR(255) NOT NULL UNIQUE,
                          password_hash VARCHAR(255) NOT NULL,
                          manager_id INTEGER,
                          role_id INTEGER NOT NULL
);

-- (3)
CREATE TABLE role (
                      id SERIAL PRIMARY KEY,
                      name VARCHAR(255) NOT NULL UNIQUE,
                      access_level SMALLINT NOT NULL UNIQUE
);

-- (4)
CREATE TABLE departament (
                             id SERIAL PRIMARY KEY,
                             name VARCHAR(255) NOT NULL UNIQUE,
                             chief_id INTEGER NOT NULL,
                             company_id INTEGER NOT NULL,
                             UNIQUE (chief_id)
);

-- (5) join table
CREATE TABLE employee_of_departament (
                                         id SERIAL PRIMARY KEY,
                                         departament_id INTEGER NOT NULL,
                                         employee_id INTEGER NOT NULL
);

-- (6)
CREATE TABLE todo_list (
                           id SERIAL PRIMARY KEY,
                           title VARCHAR(255) NOT NULL UNIQUE,
                           description VARCHAR(255),
                           status SMALLINT NOT NULL,
                           deadline TIMESTAMPTZ NOT NULL,
                           employee_id INTEGER NOT NULL
);

-- (7)
CREATE TABLE todo_item (
                           id SERIAL PRIMARY KEY,
                           title VARCHAR(255) NOT NULL UNIQUE,
                           description VARCHAR(255),
                           done BOOLEAN NOT NULL,
                           todo_list_id INTEGER NOT NULL,
                           deadline TIMESTAMPTZ NOT NULL,
                           optional BOOLEAN NOT NULL,
                           employee_id INTEGER
);

-- (8) join table
CREATE TABLE departament_task (
                                  id SERIAL PRIMARY KEY,
                                  departament_id INTEGER NOT NULL,
                                  todo_list_id INTEGER NOT NULL
);

-- (9)
CREATE TABLE log (
                     id UUID PRIMARY KEY,
                     log_level SMALLINT NOT NULL,
                     message VARCHAR(255) NOT NULL,
                     time TIMESTAMPTZ NOT NULL
);

-- ========================
-- FOREIGN KEYS
-- ========================

ALTER TABLE employee
    ADD CONSTRAINT fk_employee_manager FOREIGN KEY (manager_id) REFERENCES employee (id),
    ADD CONSTRAINT fk_employee_role FOREIGN KEY (role_id) REFERENCES role (id);

ALTER TABLE departament
    ADD CONSTRAINT fk_departament_company FOREIGN KEY (company_id) REFERENCES company (id),
    ADD CONSTRAINT fk_departament_chief FOREIGN KEY (chief_id) REFERENCES employee (id);

ALTER TABLE employee_of_departament
    ADD CONSTRAINT fk_emp_dep_departament FOREIGN KEY (departament_id) REFERENCES departament (id),
    ADD CONSTRAINT fk_emp_dep_employee FOREIGN KEY (employee_id) REFERENCES employee (id);

ALTER TABLE todo_list
    ADD CONSTRAINT fk_todo_list_employee FOREIGN KEY (employee_id) REFERENCES employee (id);

ALTER TABLE todo_item
    ADD CONSTRAINT fk_todo_item_employee FOREIGN KEY (employee_id) REFERENCES employee (id),
    ADD CONSTRAINT fk_todo_item_todo_list FOREIGN KEY (todo_list_id) REFERENCES todo_list (id);

ALTER TABLE departament_task
    ADD CONSTRAINT fk_dep_task_departament FOREIGN KEY (departament_id) REFERENCES departament (id),
    ADD CONSTRAINT fk_dep_task_todo_list FOREIGN KEY (todo_list_id) REFERENCES todo_list (id);
