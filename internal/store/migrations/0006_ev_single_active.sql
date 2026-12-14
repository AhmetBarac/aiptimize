-- Only one active EV plan per charger. New saves used to leave the previous
-- plan active too, so two rows showed "Active"; keep the newest and clear the
-- rest.
UPDATE ev_plans SET active = 0
WHERE active = 1
  AND id NOT IN (SELECT MAX(id) FROM ev_plans WHERE active = 1 GROUP BY charger_id);
