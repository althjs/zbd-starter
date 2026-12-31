-- seed 파일 하나 앞 — 넣기 전 모습(build.sh 가 앞에 SET @seed_file := '이름' 을 붙인다)
SET @seed_new := NOT EXISTS (SELECT 1 FROM seed_files WHERE name = @seed_file);
DROP TEMPORARY TABLE IF EXISTS seed_had_menus, seed_had_roles;
-- 색인 필수 — 없으면 post.sql 의 비교가 권한 수의 제곱이라 권한이 많은 사이트는 파일마다 십여 초씩 DB 가 CPU 를 붙잡는다
CREATE TEMPORARY TABLE seed_had_menus (KEY (menuId, hostingId)) AS SELECT menuId, hostingId FROM admin_menus;
CREATE TEMPORARY TABLE seed_had_roles (KEY (groupId, menuId)) AS SELECT groupId, menuId FROM admin_role_menus;
