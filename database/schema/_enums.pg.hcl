enum "banner_type" {
  schema = schema.public
  values = ["standard", "featured"]
}

enum "rotation_type" {
  schema = schema.public
  values = ["none", "daily", "weekly", "monthly"]
}

enum "rotation_order_mode" {
  schema = schema.public
  values = ["auto", "manual", "random"]
}

enum "card_rarity" {
  schema = schema.public
  values = ["common", "rare", "epic", "legendary", "prismatic"]
}

enum "card_event" {
  schema = schema.public
  values = ["new_year", "chinese_new_year", "valentine", "songkran", "halloween", "loy_krathong", "christmas"]
}

enum "check_in_type" {
  schema = schema.public
  values = ["recurring", "streak", "calendar"]
}

enum "check_in_reset_policy" {
  schema = schema.public
  values = ["rolling", "daily_reset", "weekly_reset", "monthly_reset"]
}
