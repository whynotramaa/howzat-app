ALTER TABLE match ADD COLUMN old_token TEXT NOT NULL DEFAULT '';
ALTER TABLE tournament ADD COLUMN old_token TEXT NOT NULL DEFAULT '';
UPDATE match SET old_token = public_token;
UPDATE tournament SET old_token = public_token;
UPDATE match SET public_token = substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1);
UPDATE tournament SET public_token = substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1) ||
  substr('abcdefghjkmnpqrstuvwxyz23456789', 1 + abs(random() % 31), 1);
CREATE INDEX match_old_token ON match (old_token);
CREATE INDEX tournament_old_token ON tournament (old_token);
