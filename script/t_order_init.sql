create table t_order (
  id bigint auto_increment primary key,
  order_id varchar(255) not null,
  ctime timestamp default CURRENT_TIMESTAMP not null,
  utime timestamp default CURRENT_TIMESTAMP not null,
  sku_id bigint not null,
  num int not null,
  price int not null,
  uid bigint not null,
  constraint order_pk2 unique(order_id)
);

-- id,order_id,ctime,utime,sku_id,num,price,uid



create table t_sku(
  id bigint auto_increment primary key,
  name varchar(10) not null,
  price int null,
  ctime timestamp default CURRENT_TIMESTAMP not null,
  utime timestamp default CURRENT_TIMESTAMP not null,
  num int null 
);

create table t_user(
                       id bigint auto_increment primary key,
                       name varchar(20) not null,
                       ctime timestamp default CURRENT_TIMESTAMP not null,
                       utime timestamp default CURRENT_TIMESTAMP on update CURRENT_TIMESTAMP not null
);



-- 用户表：3 个用户
INSERT INTO t_user (id, name) VALUES
                                  (1, 'Alice'),
                                  (2, 'Bob'),
                                  (3, 'Charlie');

-- SKU 表：3 个商品，价格单位：分
INSERT INTO t_sku (id, name, price, num) VALUES
                                             (1, 'A', 100, 20000),
                                             (2, 'B', 200, 200000),
                                             (3, 'C', 300, 3000000);

-- 订单表：3 条订单，uid 引用 t_user.id，sku_id 引用 t_sku.id
INSERT INTO t_order (order_id, sku_id, num, price, uid) VALUES
                                                            ('ORD-20261226-001', 1, 2, 100, 1),
                                                            ('ORD-20261226-002', 2, 1, 200, 2),
                                                            ('ORD-20261226-003', 3, 3, 300, 3);