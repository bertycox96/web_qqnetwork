-- +migrate Up
INSERT INTO user_roles (name)
VALUES ('admin'),
       ('user');

INSERT INTO users (role_id, name, surname, username, email, password, avatar_link)
VALUES (1, 'Bob', 'Marley', 'bobmarley', 'bobmarley@gmail.com', '356a192b7913b04c54574d18c28d46e6395428ab', 'link'),
       (2, 'Harley', 'Quinn', 'harleyquinn', 'harleyquinn@gmail.com', 'da4b9237bacccdf19c0760cab7aec4a8359010b0', 'link'),
       (1, 'Robinson', 'Crusoe', 'robinsoncrusoe', 'robinsoncrusoe@gmail.com', '77de68daecd823babbb58edb1c8e14d7106e83bb', 'link'),
       (1, 'Mike', 'Jackson', 'mikejackson', 'mikejakson@gmail.com', '1b6453892473a467d07372d45eb05abc2031647a', 'link'),
       (2, 'Leonardo', 'DiCaprio', 'harleyquinn', 'harleyquinn@gmail.com', 'ac3478d69a3c81fa62e60f5c3696165a4e5e6ac4', 'link'),
       (2, 'Olena', 'Rabson', 'olenarabson', 'olenarabson@gmail.com', 'c1dfd96eea8cc2b62785275bca38ac261256e278', 'link'),
       (1, 'Volodymyr', 'Leplento', 'volodymyrleplento', 'volodymyrleplento@gmail.com', '902ba3cda1883801594b6e1b452790cc53948fda', 'link'),
       (1, 'Rick', 'Davemoon', 'rickdavemoon', 'rickdavemoon@gmail.com', 'fe5dbbcea5ce7e2988b8c69bcfdfde8904aabc1f', 'link'),
       (1, 'Paul', 'Harington', 'paulharington', 'paulharington@gmail.com', '0ade7c2cf97f75d009975f4d720d1fa6c19f4897', 'link');

INSERT INTO followers (source_id, target_id)
VALUES (1, 2),
       (1, 3),
       (1, 4),
       (1, 6),
       (2, 1),
       (3, 1),
       (3, 2),
       (6, 4),
       (5, 1),
       (2, 3),
       (4, 3),
       (6, 5),
       (4, 1),
       (6, 1),
       (8, 2);

INSERT INTO posts (user_id, message, creation_date)
VALUES (1, 'Hello world!', 1657504800),
       (2, 'Hello Golang!', 1657501200),
       (6, 'Hello everybody!', 1657501200),
       (1, 'Sit sit sit cursus dolor et ornare ipsum lectus dictum. Pellentesque eget cursus pellentesque mattis vestibulum dolor et nulla ultricies. Imperdiet quam, dictum. Et velit vestibulum eleifend adipiscin', 1625961600),
       (1, 'Et velit vestibulum eleifend adipiscin', 1662940807),
       (2, 'Hello Ruby!', 1660262408);

INSERT INTO posts (user_id, source_post_id, message, creation_date)
VALUES (3, 1, 'I repost it from id_post=1', 1654992006),
       (2, 2, 'I repost it from id_post=2', 1657501205),
       (1, 3, 'Bye C++', 1660262403),
       (3, 7, 'I repost it from id_post=7', 1654992002),
       (1, 10, 'I repost it from id_post=10', 1657501201),
       (1, 11, 'I repost it from id_post=11', 1660262404);

INSERT INTO likes (post_id, user_id)
VALUES (1, 1),
       (1, 2),
       (1, 3),
       (3, 2),
       (3, 1),
       (4, 2),
       (3, 4),
       (4, 1);

-- +migrate Down