# Shared by backup.sh and restore.sh.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
REPO=$(git -C "$(dirname "${BASH_SOURCE[0]}")" remote get-url origin)

# Fails when GitHub cannot be reached, so that never looks like there are none.
fetch_backups() {
  local branch
  branch=$(git ls-remote --heads "$REPO" backups)
  if [ -n "$branch" ]; then git clone -q --depth 1 -b backups "$REPO" "$work/backups"
  else mkdir "$work/backups"
  fi
}

# Keeps the newest files with this name: prune NAME COUNT
prune() {
  find "$work/backups" -name "$1-*.dump" | sort -r | tail -n +$(($2 + 1)) | xargs -r rm --
}

# One commit without history, or the repo would keep every old backup forever
push_backups() {
  rm -rf "$work/backups/.git"
  git -C "$work/backups" init -q -b backups
  git -C "$work/backups" add .
  git -C "$work/backups" -c user.name=zakiverse-backup -c user.email=backup@localhost commit -qm "$1"
  git -C "$work/backups" push -q --force "$REPO" backups
}
