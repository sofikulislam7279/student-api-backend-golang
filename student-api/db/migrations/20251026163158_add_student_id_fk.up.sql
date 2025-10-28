ALTER TABLE `users`
    ADD COLUMN `student_id` INT NULL;

ALTER TABLE `users`
    ADD CONSTRAINT `student_id_fk`
    FOREIGN KEY (`student_id`)
    REFERENCES `students` (`id`)
    ON DELETE SET NULL;
