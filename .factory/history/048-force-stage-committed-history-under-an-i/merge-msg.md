stageHistory now runs `git add -f -- .factory/history` so committed history
stages even when the repo's .gitignore ignores .factory/ as a whole directory
(a tracked ignore rule outranks the info/exclude re-include, so the plain add
silently staged nothing).

factory init now warns when root .gitignore ignores .factory/ entirely and
suggests ".factory/*" + "!.factory/history/"; nothing extra is printed when no
such rule exists. The repo's own .gitignore is updated to that pattern.

Regression tests: TestStageHistoryUnderIgnoredFactoryDir (fails before the
-f change), TestFactoryIgnoreWarning.
