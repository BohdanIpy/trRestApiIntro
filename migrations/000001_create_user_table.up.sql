-- Converted for PostgreSQL 16+
-- Original source: Oracle SQL Developer Data Modeler 24.3.1
-- Author: converted by BohdanIpy

-- (1) Roles
CREATE TABLE role (
                      id SERIAL PRIMARY KEY,
                      name VARCHAR(255) NOT NULL UNIQUE,
                      access_level SMALLINT NOT NULL UNIQUE
);

-- (2) Employees
CREATE TABLE employee (
                          id SERIAL PRIMARY KEY,
                          name VARCHAR(255) NOT NULL,
                          username VARCHAR(255) NOT NULL UNIQUE,
                          password_hash TEXT NOT NULL,
                          boss_id INTEGER,
                          role_id INTEGER NOT NULL,
                          CONSTRAINT employee_boss_fk FOREIGN KEY (boss_id)
                              REFERENCES employee(id)
                              ON DELETE SET NULL,
                          CONSTRAINT employee_role_fk FOREIGN KEY (role_id)
                              REFERENCES role(id)
                              ON DELETE SET NULL
);

-- (3) Company with CEO
CREATE TABLE company (
                         id SERIAL PRIMARY KEY,
                         name VARCHAR(255) NOT NULL UNIQUE,
                         ceo_id INTEGER NOT NULL
);
ALTER TABLE company ADD CONSTRAINT company_employee_fk FOREIGN KEY (ceo_id) REFERENCES employee(id);

-- (4) departament with the responsible
CREATE TABLE departament (
                             id SERIAL PRIMARY KEY,
                             name VARCHAR(255) NOT NULL UNIQUE,
                             chief_id INTEGER NOT NULL,
                             CONSTRAINT departament_employee_fk FOREIGN KEY (chief_id)
                                 REFERENCES employee(id)
);

-- (5) todo_list
CREATE TABLE todo_list (
                           id SERIAL PRIMARY KEY,
                           title VARCHAR(255) NOT NULL UNIQUE,
                           description TEXT,
                           status BOOLEAN NOT NULL DEFAULT FALSE,
                           deadline TIMESTAMPTZ NOT NULL
);

-- (6) todo_item
CREATE TABLE todo_item (
                           id SERIAL PRIMARY KEY,
                           title VARCHAR(255) NOT NULL UNIQUE,
                           description TEXT,
                           done BOOLEAN NOT NULL DEFAULT FALSE,
                           todo_list_id INTEGER NOT NULL,
                           deadline TIMESTAMPTZ NOT NULL,
                           optional BOOLEAN NOT NULL DEFAULT FALSE,
                           employee_id INTEGER,
                           CONSTRAINT todo_item_todo_list_fk FOREIGN KEY (todo_list_id)
                               REFERENCES todo_list(id)
                               ON DELETE CASCADE,
                           CONSTRAINT todo_item_employee_fk FOREIGN KEY (employee_id)
                               REFERENCES employee(id)
                               ON DELETE SET NULL
);
-- (7) join table
CREATE TABLE departament_task (
                                  id UUID PRIMARY KEY,
                                  departament_id INTEGER NOT NULL,
                                  todo_list_id INTEGER NOT NULL,
                                  CONSTRAINT departament_task_departament_fk FOREIGN KEY (departament_id)
                                      REFERENCES departament(id)
                                      ON DELETE CASCADE,
                                  CONSTRAINT departament_task_todo_list_fk FOREIGN KEY (todo_list_id)
                                      REFERENCES todo_list(id)
                                      ON DELETE CASCADE
);

-- (8) join table between employee and todo_list
CREATE TABLE employee_task (
                               id UUID PRIMARY KEY,
                               employee_id INTEGER NOT NULL,
                               todo_list_id INTEGER NOT NULL,
                               CONSTRAINT employee_task_employee_fk FOREIGN KEY (employee_id)
                                   REFERENCES employee(id)
                                   ON DELETE CASCADE,
                               CONSTRAINT employee_task_todo_list_fk FOREIGN KEY (todo_list_id)
                                   REFERENCES todo_list(id)
                                   ON DELETE CASCADE
);

-- (9) join table
CREATE TABLE workers_of_departament (
                                        id UUID PRIMARY KEY,
                                        departament_id INTEGER NOT NULL,
                                        employee_id INTEGER NOT NULL,
                                        CONSTRAINT workers_of_departament_departament_fk FOREIGN KEY (departament_id)
                                            REFERENCES departament(id)
                                            ON DELETE CASCADE,
                                        CONSTRAINT workers_of_departament_employee_fk FOREIGN KEY (employee_id)
                                            REFERENCES employee(id)
                                            ON DELETE CASCADE
);

-- (10) logs
CREATE TABLE logs (
                      id UUID PRIMARY KEY,
                      log_level SMALLINT NOT NULL,
                      message VARCHAR(255) NOT NULL,
                      time TIMESTAMPTZ NOT NULL DEFAULT now()
);
