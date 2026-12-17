on run argv
    set tabNumber to (item 1 of argv) as integer
    if tabNumber < 0 or tabNumber > 9 then return
    if application id "com.apple.Safari" is not running then return
    tell application id "com.apple.Safari"
        if not frontmost then return
        if (count of windows) is 0 then return
        set targetWindow to front window
        set tabCount to count of tabs of targetWindow
        if tabNumber is 0 then
            if tabCount > 1 then close current tab of targetWindow
        else if tabNumber is 8 or tabNumber is 9 then
            if tabCount < 2 then return
            set currentIndex to index of current tab of targetWindow
            set destination to my adjacentTab(tabNumber, currentIndex, tabCount)
            set current tab of targetWindow to tab destination of targetWindow
        else if tabNumber ≤ tabCount then
            set current tab of targetWindow to tab tabNumber of targetWindow
        end if
    end tell
end run

on adjacentTab(keyNumber, currentIndex, tabCount)
    if keyNumber is 8 then return ((currentIndex + tabCount - 2) mod tabCount) + 1
    return (currentIndex mod tabCount) + 1
end adjacentTab
