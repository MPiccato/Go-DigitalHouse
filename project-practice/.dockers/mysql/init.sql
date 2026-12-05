CREATE DATABASE IF NOT EXISTS go_course_users;
USE go_course_users;

CREATE TABLE IF NOT EXISTS `go_course_users`.`users` (
    id INT AUTO_INCREMENT PRIMARY KEY,
    first_name VARCHAR(45) NULL,
    last_name VARCHAR(45) NULL,
    email VARCHAR(45) NULL
);
