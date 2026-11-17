# Git Ready — Project Documentation & Audit Report

**Author:** yotoulali  
**Repository:** `hello`  
**Date:** November 2026  

---

## Overview

This report documents the step-by-step workflow, Git commands, challenges encountered, solutions implemented, and core concepts learned throughout the **Git Ready** project. Every exercise was completed inside the `work/` directory, verified through commit history, and submitted to Gitea.

---

## 1. Setting Up Git & Initial Commits

### Process & Commands
Initialized the `hello` repository, configured user identity, renamed the default branch from `master` to `main`, and created granular commits—including splitting adjacent line edits into separate commits using interactive patch staging.

```bash
# Configure identity
git config --global user.name "name"
git config --global user.email "email"

# Initialize repository and create initial commits
mkdir -p work/hello && cd work/hello
git init
git add hello.sh
git commit -m "Add hello.sh"

# Rename default branch to main
git branch -m main

# Stage specific lines into two separate commits using interactive patch mode
git reset HEAD hello.sh
git add -p hello.sh   # Selected 'e' to edit hunk and keep only line 3
git commit -m "Add comment in line 3"

git add hello.sh      # Staged remaining lines 4 and 5
git commit -m "Update lines 4 and 5"
```

### Challenge & Solution
* **Challenge:** Lines 3, 4, and 5 were adjacent in `hello.sh`, so `git add -p` could not automatically split them with `s`.
* **Solution:** Used `e` (edit hunk) inside `git add -p` to manually remove lines 4 and 5 from the staging patch, committed line 3 first, and then staged and committed lines 4 and 5 separately.

---

## 2. History Inspection, Checkout & Tagging

### Process & Commands
Explored commit history with formatted logs, navigated past snapshots without altering branch history, and tagged release milestones (`v1` and `v1-beta`).

```bash
# View condensed and personalized commit logs
git log --oneline
git log -n 2
git log --since="5 minutes ago"
git log --pretty=format:"* %h %ad | %s%d [%an]" --date=short

# Inspect historical snapshots (detached HEAD) and return to main
git checkout e45038d
cat hello.sh
git checkout HEAD^
cat hello.sh
git switch main

# Tag current and previous versions without using commit hashes
git tag v1
git tag v1-beta HEAD^
git tag -l
```

### Lesson Learned
* Checking out a commit hash or relative ref (`HEAD^`) enters a **detached HEAD** state, which is safe for inspecting historical snapshots without modifying branch tips. Always return to the active branch (`git switch main`) before making new commits.

---
## 3. Undoing Changes, Garbage Collection & Amending Commits

### Process & Commands
Practiced undoing changes across all three Git states (working directory, staging area, and committed history), permanently purging unreferenced commits, and amending the latest commit.

```bash
# 1. Discard unstaged working directory changes
git restore hello.sh

# 2. Unstage and discard staged changes
git add hello.sh
git restore --staged hello.sh
git restore hello.sh

# 3. Revert committed changes safely via a new revert commit
git add hello.sh
git commit -m "Update hello.sh with unwanted changes"
git revert HEAD --no-edit

# 4. Tag, reset to v1, and permanently purge unreferenced commits
git tag oops
git reset v1
git log --oneline --all   # Still displays 'oops' commit
git tag -d oops
git reflog expire --expire=now --all
git gc --prune=now

# 5. Amend the last commit to include forgotten author email
git add hello.sh
git commit -m "Add author comment to hello.sh"
git commit hello.sh --amend --no-edit
```

### Challenges & Solutions
* **Challenge 1 (`git revert HEAD^` vs `git revert HEAD`):** Initially ran `git revert HEAD^`, which attempted to undo the parent commit (`v1`) instead of the unwanted commit (`HEAD`), causing a merge conflict. Resolved by resetting to the unwanted commit and running `git revert HEAD`.
* **Challenge 2 (Purging unreferenced commits):** Running `git gc` alone did not remove the deleted commits because the `oops` tag and reflog still referenced them. Deleting the tag (`git tag -d oops`), expiring the reflog (`git reflog expire --expire=now --all`), and running `git gc --prune=now` permanently removed them from history.

---

## 4. Moving Files & Git Internals (`.git/` Directory)

### Process & Commands
Moved `hello.sh` into `lib/` while preserving rename history, added a `Makefile`, and inspected raw Git objects (`commit`, `tree`, and `blob`).

```bash
# Move file and add Makefile
mkdir lib
git mv hello.sh lib
git commit -m "Move hello.sh to lib directory"
git add Makefile
git commit -m "Add Makefile"

# Inspect latest object hash, type, and content
LATEST_HASH=$(git rev-parse HEAD)
git cat-file -t $LATEST_HASH
git cat-file -p $LATEST_HASH

# Dump root tree, lib/ subtree, and hello.sh blob
git cat-file -p HEAD^{tree}
git cat-file -p HEAD:lib
git cat-file -p HEAD:lib/hello.sh
```

### Audit Notes: Purpose of `.git/` Subdirectories & Files
* **`objects/`:** Stores all repository data as zlib-compressed objects identified by 40-character SHA-1 hashes:
  * **Blobs:** Raw file contents (without filenames).
  * **Trees:** Directory listings mapping permissions, object types, and hashes to filenames.
  * **Commits:** Snapshots linking a root tree, parent commit(s), author metadata, and commit message.
  * **`pack/` & `info/`:** `pack/` stores delta-compressed `.pack` archives and `.idx` lookup indexes generated by `git gc`; `info/` stores auxiliary metadata like `packs` and `alternates`.
* **`HEAD`:** A text file pointing to the currently checked-out branch (`ref: refs/heads/main`) or a raw commit hash when in detached HEAD state.
* **`refs/`:** Stores human-readable pointers to commit hashes, organized into `refs/heads/` (local branches), `refs/tags/` (tags), and `refs/remotes/` (remote-tracking branches).
* **`config`:** Plain-text local repository configuration file storing repository settings, remote URLs, and branch tracking rules.

---

## 5. Branching, Merge Conflicts & Rebasing

### Process & Commands
Developed new greeter functionality on a separate `greet` branch, compared branches, resolved a merge conflict with `main`, and practiced rebasing followed by a fast-forward merge.

```bash
# Create and switch to greet branch
git switch -c greet
git add lib/greeter.sh && git commit -m "Add greeter.sh"
git add lib/hello.sh && git commit -m "Update hello.sh to call Greeter function from greeter.sh"
git add Makefile && git commit -m "Update Makefile to run updated lib/hello.sh"

# Switch to main, add README.md, and inspect diverging branch graph
git switch main
git diff main greet -- Makefile lib/hello.sh lib/greeter.sh
git add README.md && git commit -m "Add README.md"
git log --all --graph --oneline

# Merge main into greet, trigger conflict on lib/hello.sh, and resolve
git switch greet
git merge main
git switch main
git add lib/hello.sh && git commit -m "Update hello.sh to read value from user"
git switch greet
git merge main   # Conflict in lib/hello.sh
git checkout --theirs lib/hello.sh
git add lib/hello.sh
git commit -m "Update hello.sh and resolve the conflict"

# Reset greet to pre-merge state, rebase onto main, and fast-forward merge
git reset --hard b21e56c
git rebase main
git checkout --theirs lib/hello.sh
git add lib/hello.sh
git rebase --continue

git switch main
git merge greet  # Fast-forward merge
```

### Audit Notes: Fast-Forwarding, Merging vs. Rebasing
* **Fast-Forwarding:** Occurs during `git merge` when the target branch (`main`) has no new commits since the source branch (`greet`) diverged or rebased onto it. Git simply moves the `main` pointer forward to `greet`'s latest commit without creating a merge commit.
* **Merging (`git merge`):** Preserves exact chronological history and branching structure by joining two diverging branches with a new merge commit.
* **Rebasing (`git rebase`):** Replays feature commits sequentially on top of the target branch's latest commit, creating new commit hashes and producing a clean, linear history. *(Never rebase commits already pushed to a shared public branch.)*

---

## 6. Local, Remote & Bare Repositories

### Process & Commands
Cloned the repository locally, inspected remote tracking branches, pushed to Gitea, and configured a bare repository (`hello.git`) as a shared central hub.

```bash
# Clone hello into cloned_hello and inspect remotes
cd ..
git clone hello cloned_hello
cd cloned_hello
git remote show origin
git branch -a

# Fetch and pull updates from original repository
git fetch origin
git log --oneline --graph --all
git pull origin main
git branch greet origin/greet

# Add Gitea remote to original repository and push branches
cd ../hello
git remote add remoteHello https://zone01oujda.ma
git push remoteHello -u main greet
git push remoteHello --tags

# Create bare repository, add as remote, push updates, and pull in cloned_hello
cd ..
git clone --bare hello hello.git
cd hello
git remote add remoteBareHello ../hello.git
git add README.md && git commit -m "Update README.md in original repo"
git push remoteBareHello main

cd ../cloned_hello
git pull ../hello.git
```

### Audit Questions & Answers
* **Q: What is the single Git command equivalent to fetching and merging changes from a remote into the local `main` branch?**  
  **A:** `git pull origin main` (or `git pull` when already on a tracking branch), which combines `git fetch` and `git merge` into a single step.
* **Q: What is a bare repository and why is it needed?**  
  **A:** A bare repository (hello.git) is a Git repository with no working directory—it stores only the internal Git objects, refs, and history directly at its root. It is needed as a safe central server so multiple team members or devices can push and pull changes without conflicting with an active checked-out working tree.