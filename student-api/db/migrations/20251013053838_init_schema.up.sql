CREATE TABLE `students` (
  `id` int PRIMARY KEY NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL,
  `email` varchar(100) UNIQUE NOT NULL,
  `department` varchar(100) NOT NULL,
  `roll_number` varchar(50) UNIQUE NOT NULL,
  `registration_no` varchar(50) UNIQUE NOT NULL,
  `session` varchar(50),
  `year` int CHECK (`year` >= 1 AND `year` <= 4),
  `semester` int CHECK (`semester` >= 1 AND `semester` <= 8),
  `cgpa` decimal(3,2) CHECK (`cgpa` >= 0.00 AND `cgpa` <= 4.00),
  `created_at` datetime DEFAULT (now()),
  `updated_at` datetime
);
