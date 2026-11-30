Gate a Lessons section in the judge brief on task friction: when any task
has fix rounds or a -[blocking] line in its verify doc, the brief now shows
the current project lessons and instructs the judge to append at most one
line via `factory write lessons --append`, only for a convention a future
builder would trip on again. Briefs for clean runs stay unchanged.
TestBriefJudgeLessons covers both the friction and no-friction paths.
