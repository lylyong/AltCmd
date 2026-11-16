package main

import "strings"

const (
	languageEnglish     = "en"
	languageSimplified  = "zh-CN"
	languageTraditional = "zh-TW"
	languageJapanese    = "ja"
	languageFrench      = "fr"
	languageGerman      = "de"
)

var translations = map[string][6]string{
	"menu_settings":                     {"Settings...", "设置...", "設定...", "設定...", "Paramètres...", "Einstellungen..."},
	"menu_game":                         {"Game mode", "游戏模式", "遊戲模式", "ゲームモード", "Mode jeu", "Spielmodus"},
	"menu_startup":                      {"Run at sign-in", "开机自启动", "開機自動啟動", "サインイン時に起動", "Lancer à la connexion", "Beim Anmelden starten"},
	"menu_console":                      {"Show trace console", "显示追踪终端", "顯示追蹤主控台", "トレースコンソールを表示", "Afficher la console de suivi", "Protokollkonsole anzeigen"},
	"menu_reload":                       {"Reload configuration", "重载配置", "重新載入設定", "設定を再読み込み", "Recharger la configuration", "Konfiguration neu laden"},
	"menu_update":                       {"Check for updates...", "检查更新...", "檢查更新...", "更新を確認...", "Rechercher des mises à jour...", "Nach Updates suchen..."},
	"menu_about":                        {"About AltCmd...", "关于 AltCmd...", "關於 AltCmd...", "AltCmd について...", "À propos d’AltCmd...", "Über AltCmd..."},
	"menu_project_homepage":             {"Project homepage", "项目主页", "專案首頁", "プロジェクトホームページ", "Page du projet", "Projektseite"},
	"menu_author_homepage":              {"Author's GitHub profile", "作者 GitHub 主页", "作者的 GitHub 個人檔案", "作者の GitHub プロフィール", "Profil GitHub de l’auteur", "GitHub-Profil des Autors"},
	"menu_exit":                         {"Exit", "退出", "結束", "終了", "Quitter", "Beenden"},
	"settings_title":                    {"AltCmd Settings", "AltCmd 设置", "AltCmd 設定", "AltCmd の設定", "Paramètres d’AltCmd", "AltCmd-Einstellungen"},
	"settings_shortcut":                 {"Shortcut combination (e.g. Alt+C)", "快捷键组合（例如 Alt+C）", "快速鍵組合（例如 Alt+C）", "ショートカット（例：Alt+C）", "Raccourci (ex. Alt+C)", "Tastenkombination (z. B. Alt+C)"},
	"settings_action":                   {"Action", "执行动作", "執行動作", "アクション", "Action", "Aktion"},
	"settings_enabled":                  {"Enable this shortcut", "启用此快捷键", "啟用此快速鍵", "このショートカットを有効にする", "Activer ce raccourci", "Tastenkombination aktivieren"},
	"settings_hint":                     {"Only Alt+key is supported. Conflict checks cannot identify the app using a shortcut.", "当前仅支持 Alt+按键；冲突探测不能识别占用软件名称。", "目前僅支援 Alt+按鍵；衝突偵測無法識別佔用軟體名稱。", "Alt+キーのみ対応。競合チェックでは使用中のアプリを特定できません。", "Seul Alt+touche est pris en charge. L’application en conflit ne peut pas être identifiée.", "Nur Alt+Taste wird unterstützt. Die Anwendung, die den Konflikt verursacht, kann nicht ermittelt werden."},
	"settings_update":                   {"Update selected", "更新选中项", "更新選取項目", "選択項目を更新", "Modifier la sélection", "Auswahl aktualisieren"},
	"settings_remove":                   {"Remove selected", "删除选中项", "刪除選取項目", "選択項目を削除", "Supprimer la sélection", "Auswahl entfernen"},
	"settings_probe":                    {"Check conflicts", "探测冲突", "偵測衝突", "競合を確認", "Vérifier les conflits", "Konflikte prüfen"},
	"settings_save_hint":                {"Check conflicts after editing. Changes apply when saved.", "更新项目后点“探测冲突”；保存后立即生效。", "更新項目後按「偵測衝突」；儲存後立即生效。", "編集後に競合を確認してください。保存すると反映されます。", "Vérifiez les conflits après modification. Les changements sont appliqués à l’enregistrement.", "Prüfen Sie Konflikte nach Änderungen. Beim Speichern werden sie übernommen."},
	"settings_game_status":              {"Games: %d. Shortcuts pause while a listed game is in front.", "游戏名单：%d 项；名单中的游戏在前台时暂停。", "遊戲清單：%d 項；清單中的遊戲位於前景時暫停。", "ゲーム一覧: %d 件。一覧のゲームが前面にある間は一時停止します。", "Jeux : %d. Les raccourcis sont suspendus si un jeu listé est au premier plan.", "Spiele: %d. Tastenkombinationen pausieren, wenn ein gelistetes Spiel im Vordergrund ist."},
	"settings_add_game":                 {"Add game...", "添加游戏程序...", "新增遊戲程式...", "ゲームを追加...", "Ajouter un jeu...", "Spiel hinzufügen..."},
	"settings_remove_game":              {"Remove selected game", "删除选中游戏", "刪除選取遊戲", "選択したゲームを削除", "Supprimer le jeu sélectionné", "Ausgewähltes Spiel entfernen"},
	"settings_save":                     {"Save and apply", "保存并应用", "儲存並套用", "保存して適用", "Enregistrer et appliquer", "Speichern und anwenden"},
	"settings_cancel":                   {"Cancel", "取消", "取消", "キャンセル", "Annuler", "Abbrechen"},
	"settings_language":                 {"Language", "语言", "語言", "言語", "Langue", "Sprache"},
	"language_system":                   {"System default", "跟随系统", "跟隨系統", "システム既定", "Langue du système", "Systemstandard"},
	"language_en":                       {"English", "英语", "英文", "英語", "Anglais", "Englisch"},
	"language_zh_cn":                    {"简体中文", "简体中文", "簡體中文", "簡体字中国語", "Chinois simplifié", "Vereinfachtes Chinesisch"},
	"language_zh_tw":                    {"繁體中文", "繁体中文", "繁體中文", "繁体字中国語", "Chinois traditionnel", "Traditionelles Chinesisch"},
	"language_ja":                       {"日本語", "日语", "日文", "日本語", "Japonais", "Japanisch"},
	"language_fr":                       {"Français", "法语", "法文", "フランス語", "Français", "Französisch"},
	"language_de":                       {"Deutsch", "德语", "德文", "ドイツ語", "Allemand", "Deutsch"},
	"action_copy":                       {"Copy", "复制", "複製", "コピー", "Copier", "Kopieren"},
	"action_find":                       {"Find", "查找", "尋找", "検索", "Rechercher", "Suchen"},
	"action_refresh":                    {"Refresh", "刷新", "重新整理", "更新", "Actualiser", "Aktualisieren"},
	"action_paste":                      {"Paste", "粘贴", "貼上", "貼り付け", "Coller", "Einfügen"},
	"action_cut":                        {"Cut", "剪切", "剪下", "切り取り", "Couper", "Ausschneiden"},
	"action_undo":                       {"Undo", "撤销", "復原", "元に戻す", "Annuler", "Rückgängig"},
	"action_save":                       {"Save", "保存", "儲存", "保存", "Enregistrer", "Speichern"},
	"action_select_all":                 {"Select all", "全选", "全選", "すべて選択", "Tout sélectionner", "Alles auswählen"},
	"action_new":                        {"New", "新建", "新增", "新規作成", "Nouveau", "Neu"},
	"action_new_tab":                    {"New tab", "新建标签页", "新增索引標籤", "新しいタブ", "Nouvel onglet", "Neuer Tab"},
	"action_close_tab":                  {"Close tab", "关闭标签页", "關閉索引標籤", "タブを閉じる", "Fermer l’onglet", "Tab schließen"},
	"action_close_window":               {"Close window", "关闭窗口", "關閉視窗", "ウィンドウを閉じる", "Fermer la fenêtre", "Fenster schließen"},
	"action_switch_window":              {"Switch app window", "切换应用窗口", "切換應用程式視窗", "アプリのウィンドウを切り替え", "Changer de fenêtre de l’application", "App-Fenster wechseln"},
	"status_enabled":                    {"Enabled", "启用", "啟用", "有効", "Activé", "Aktiviert"},
	"status_disabled":                   {"Disabled", "禁用", "停用", "無効", "Désactivé", "Deaktiviert"},
	"conflict_not_enabled":              {"Disabled", "未启用", "未啟用", "無効", "Désactivé", "Deaktiviert"},
	"conflict_invalid":                  {"Invalid combination", "组合无效", "組合無效", "無効な組み合わせ", "Combinaison invalide", "Ungültige Kombination"},
	"conflict_duplicate":                {"Duplicate configuration", "配置重复", "設定重複", "設定が重複", "Configuration en double", "Doppelte Konfiguration"},
	"conflict_unknown":                  {"Unable to check", "无法探测", "無法偵測", "確認できません", "Vérification impossible", "Prüfung nicht möglich"},
	"conflict_system":                   {"System shortcut conflict", "系统热键冲突", "系統快速鍵衝突", "システムショートカットと競合", "Conflit de raccourci système", "System-Tastenkonflikt"},
	"conflict_clear":                    {"No system conflict found", "未发现系统冲突", "未發現系統衝突", "システム競合なし", "Aucun conflit système détecté", "Kein Systemkonflikt gefunden"},
	"conflict_invalid_message":          {"%s: invalid or unsupported combination", "%s：组合无效或不支持", "%s：組合無效或不支援", "%s: 無効または未対応の組み合わせ", "%s : combinaison invalide ou non prise en charge", "%s: ungültige oder nicht unterstützte Kombination"},
	"conflict_duplicate_message":        {"%s: duplicates entry %d", "%s：与配置第 %d 项重复", "%s：與設定第 %d 項重複", "%s: 項目 %d と重複", "%s : doublon de l’entrée %d", "%s: Duplikat von Eintrag %d"},
	"conflict_unknown_message":          {"%s: conflict status could not be determined", "%s：暂时无法确认是否冲突", "%s：暫時無法確認是否衝突", "%s: 競合を確認できませんでした", "%s : impossible de déterminer le conflit", "%s: Konfliktstatus konnte nicht ermittelt werden"},
	"conflict_system_message":           {"%s: Windows global shortcut is already in use (owner unknown)", "%s：Windows 全局热键已占用（占用者未知）", "%s：Windows 全域快速鍵已被佔用（佔用者未知）", "%s: Windows のグローバルショートカットは使用中です（アプリ不明）", "%s : raccourci global Windows déjà utilisé (application inconnue)", "%s: Windows-Tastenkombination ist bereits belegt (Anwendung unbekannt)"},
	"conflict_none":                     {"No detectable Windows global shortcut conflicts were found.\nThis check cannot detect shortcuts handled inside applications or other low-level keyboard hooks.", "未发现可探测的 Windows 全局热键冲突。\n此探测无法检查应用内部快捷键或其他低层键盘钩子。", "未發現可偵測的 Windows 全域快速鍵衝突。\n此偵測無法檢查應用程式內部快速鍵或其他低階鍵盤攔截。", "検出可能な Windows グローバルショートカットの競合はありません。\nアプリ内のショートカットや他の低レベルキーボードフックは検出できません。", "Aucun conflit de raccourci global Windows détectable.\nCe contrôle ne détecte pas les raccourcis internes aux applications ni les hooks clavier de bas niveau.", "Keine erkennbaren Konflikte mit globalen Windows-Tastenkombinationen.\nAnwendungsinterne Tastenkombinationen und andere Low-Level-Tastatur-Hooks werden nicht erkannt."},
	"conflict_results":                  {"Check results:\n%s\n\n“Unable to check” does not mean the configuration is invalid or conflicts. Windows does not expose which app registered a global shortcut.", "探测结果：\n%s\n\n“无法探测”不代表配置错误或存在冲突。Windows 不提供全局热键占用进程的查询接口，因此无法显示具体占用软件。", "偵測結果：\n%s\n\n「無法偵測」不代表設定錯誤或存在衝突。Windows 不提供全域快速鍵佔用程序的查詢介面，因此無法顯示佔用軟體。", "確認結果:\n%s\n\n「確認できません」は設定の誤りや競合を意味しません。Windows はグローバルショートカットを登録したアプリを公開しません。", "Résultats :\n%s\n\n« Vérification impossible » ne signifie pas que la configuration est invalide ou en conflit. Windows n’indique pas quelle application a enregistré un raccourci global.", "Prüfergebnis:\n%s\n\n„Prüfung nicht möglich“ bedeutet nicht, dass die Konfiguration ungültig ist oder ein Konflikt besteht. Windows zeigt nicht an, welche App eine globale Tastenkombination registriert hat."},
	"msg_invalid_character":             {"This shortcut contains characters that cannot be displayed. Re-enter it and update.", "该快捷键包含无法显示的字符，请重新输入并更新。", "此快速鍵包含無法顯示的字元，請重新輸入並更新。", "このショートカットには表示できない文字が含まれています。再入力して更新してください。", "Ce raccourci contient des caractères impossibles à afficher. Saisissez-le à nouveau.", "Diese Tastenkombination enthält nicht darstellbare Zeichen. Geben Sie sie erneut ein."},
	"msg_invalid_format":                {"Invalid shortcut format: %w", "快捷键格式无效：%w", "快速鍵格式無效：%w", "ショートカット形式が無効です: %w", "Format de raccourci invalide : %w", "Ungültiges Tastenkombinationsformat: %w"},
	"msg_only_alt":                      {"Only Alt+key combinations are supported (for example, Alt+C).", "当前仅支持 Alt+按键组合，例如 Alt+C", "目前僅支援 Alt+按鍵組合，例如 Alt+C", "Alt+キーの組み合わせのみ対応しています（例: Alt+C）。", "Seules les combinaisons Alt+touche sont prises en charge (ex. Alt+C).", "Nur Alt+Taste-Kombinationen werden unterstützt (z. B. Alt+C)."},
	"msg_select_action":                 {"Select an action.", "请选择一个执行动作", "請選擇執行動作", "アクションを選択してください。", "Sélectionnez une action.", "Wählen Sie eine Aktion aus."},
	"msg_select_update":                 {"Select a shortcut to update first.", "请先选择要更新的快捷键。", "請先選取要更新的快速鍵。", "更新するショートカットを選択してください。", "Sélectionnez d’abord un raccourci à modifier.", "Wählen Sie zuerst eine zu aktualisierende Tastenkombination aus."},
	"msg_select_delete":                 {"Select a shortcut to remove first.", "请先选择要删除的快捷键。", "請先選取要刪除的快速鍵。", "削除するショートカットを選択してください。", "Sélectionnez d’abord un raccourci à supprimer.", "Wählen Sie zuerst eine zu entfernende Tastenkombination aus."},
	"msg_choose_game":                   {"Select a game executable...", "选择游戏可执行文件", "選擇遊戲執行檔", "ゲームの実行ファイルを選択", "Sélectionner un exécutable de jeu", "Spielprogramm auswählen"},
	"msg_applications_filter":           {"Applications (*.exe)\x00*.exe\x00All files (*.*)\x00*.*\x00", "应用程序 (*.exe)\x00*.exe\x00所有文件 (*.*)\x00*.*\x00", "應用程式 (*.exe)\x00*.exe\x00所有檔案 (*.*)\x00*.*\x00", "アプリケーション (*.exe)\x00*.exe\x00すべてのファイル (*.*)\x00*.*\x00", "Applications (*.exe)\x00*.exe\x00Tous les fichiers (*.*)\x00*.*\x00", "Anwendungen (*.exe)\x00*.exe\x00Alle Dateien (*.*)\x00*.*\x00"},
	"msg_choose_game_failed":            {"Could not select game executable:\n%s", "选择游戏程序失败：\n%s", "選擇遊戲程式失敗：\n%s", "ゲームの実行ファイルを選択できませんでした:\n%s", "Impossible de sélectionner l’exécutable du jeu :\n%s", "Spielprogramm konnte nicht ausgewählt werden:\n%s"},
	"msg_game_duplicate":                {"%s is already in the game list.", "%s 已在游戏名单中。", "%s 已在遊戲清單中。", "%s は既にゲーム一覧にあります。", "%s figure déjà dans la liste des jeux.", "%s ist bereits in der Spieleliste."},
	"msg_save_games_failed":             {"Could not save game list:\n%s", "保存游戏名单失败：\n%s", "儲存遊戲清單失敗：\n%s", "ゲーム一覧を保存できませんでした:\n%s", "Impossible d’enregistrer la liste des jeux :\n%s", "Spieleliste konnte nicht gespeichert werden:\n%s"},
	"msg_game_added":                    {"Added %s and enabled game mode.\nAlt shortcuts pause while this process is in the foreground.", "已添加 %s，并自动开启游戏模式。\n该程序成为前台窗口时，Alt 快捷键映射会暂停。", "已新增 %s，並自動開啟遊戲模式。\n此程序位於前景時，Alt 快速鍵對應會暫停。", "%s を追加し、ゲームモードを有効にしました。\nこのプロセスが前面にある間、Alt ショートカットを一時停止します。", "%s a été ajouté et le mode jeu activé.\nLes raccourcis Alt sont suspendus lorsque ce processus est au premier plan.", "%s wurde hinzugefügt und der Spielmodus aktiviert.\nAlt-Tastenkombinationen pausieren, solange dieser Prozess im Vordergrund ist."},
	"msg_game_mode_enabled":             {"Game mode is enabled.", "游戏模式已开启。", "遊戲模式已啟用。", "ゲームモードが有効です。", "Le mode jeu est activé.", "Spielmodus ist aktiviert."},
	"msg_select_game_delete":            {"Select a game to remove first.", "请先选择要删除的游戏程序。", "請先選取要刪除的遊戲程式。", "削除するゲームを選択してください。", "Sélectionnez d’abord un jeu à supprimer.", "Wählen Sie zuerst ein zu entfernendes Spiel aus."},
	"msg_game_removed":                  {"%s was removed from the game list.", "%s 已从游戏名单中删除。", "%s 已從遊戲清單中刪除。", "%s をゲーム一覧から削除しました。", "%s a été supprimé de la liste des jeux.", "%s wurde aus der Spieleliste entfernt."},
	"msg_not_exe":                       {"The selected file is not an .exe executable.", "所选文件不是 .exe 可执行文件", "所選檔案不是 .exe 執行檔", "選択したファイルは .exe 実行ファイルではありません。", "Le fichier sélectionné n’est pas un exécutable .exe.", "Die ausgewählte Datei ist keine .exe-Datei."},
	"msg_save_config_failed":            {"Could not save configuration:\n%s", "保存配置失败：\n%s", "儲存設定失敗：\n%s", "設定を保存できませんでした:\n%s", "Impossible d’enregistrer la configuration :\n%s", "Konfiguration konnte nicht gespeichert werden:\n%s"},
	"msg_invalid_action_item":           {"Action in entry %d is not supported.", "第 %d 项动作不受支持。", "第 %d 項動作不受支援。", "%d 件目のアクションはサポートされていません。", "L’action de l’entrée %d n’est pas prise en charge.", "Aktion in Eintrag %d wird nicht unterstützt."},
	"msg_invalid_shortcut_item":         {"Shortcut in entry %d is invalid; only Alt+key is supported.", "第 %d 项快捷键无效；目前只支持 Alt+按键组合。", "第 %d 項快速鍵無效；目前只支援 Alt+按鍵組合。", "%d 件目のショートカットが無効です。Alt+キーのみ対応しています。", "Le raccourci de l’entrée %d est invalide ; seul Alt+touche est pris en charge.", "Tastenkombination in Eintrag %d ungültig; nur Alt+Taste wird unterstützt."},
	"msg_duplicate_shortcut_item":       {"Shortcut in entry %d duplicates another entry.", "第 %d 项快捷键与其他项目重复。", "第 %d 項快速鍵與其他項目重複。", "%d 件目のショートカットが他の項目と重複しています。", "Le raccourci de l’entrée %d est en double.", "Tastenkombination in Eintrag %d ist doppelt vorhanden."},
	"msg_settings_open_failed":          {"Could not open settings:\n%s", "无法打开设置窗口：\n%s", "無法開啟設定視窗：\n%s", "設定を開けませんでした:\n%s", "Impossible d’ouvrir les paramètres :\n%s", "Einstellungen konnten nicht geöffnet werden:\n%s"},
	"msg_settings_saved_startup_failed": {"Settings were saved and applied, but run-at-sign-in could not be updated:\n%s", "配置已保存并生效，但更新开机自启动失败：\n%s", "設定已儲存並生效，但更新開機自動啟動失敗：\n%s", "設定は保存・適用されましたが、サインイン時の起動を更新できませんでした:\n%s", "Les paramètres sont enregistrés et appliqués, mais le démarrage à la connexion n’a pas pu être mis à jour :\n%s", "Einstellungen wurden gespeichert und angewendet, aber der Autostart konnte nicht aktualisiert werden:\n%s"},
	"about_title":                       {"About AltCmd", "关于 AltCmd", "關於 AltCmd", "AltCmd について", "À propos d’AltCmd", "Über AltCmd"},
	"about_description":                 {"Windows system-tray shortcut utility", "Windows 常驻托盘快捷键工具", "Windows 常駐系統匣快速鍵工具", "Windows 用トレイ常駐ショートカットツール", "Utilitaire de raccourcis dans la zone de notification Windows", "Windows-Tool für Tastenkombinationen im Infobereich"},
	"about_group":                       {"QQ group: 1102396065 (click to copy)", "QQ群：1102396065（点击复制）", "QQ群：1102396065（按一下複製）", "QQ グループ: 1102396065（クリックしてコピー）", "Groupe QQ : 1102396065 (cliquer pour copier)", "QQ-Gruppe: 1102396065 (zum Kopieren klicken)"},
	"about_check_update":                {"Check updates...", "检查更新...", "檢查更新...", "更新確認...", "Mises à jour...", "Updates suchen..."},
	"about_close":                       {"Close", "关闭", "關閉", "閉じる", "Fermer", "Schließen"},
	"about_checking":                    {"Checking for updates...", "正在检查更新...", "正在檢查更新...", "更新を確認しています...", "Recherche de mises à jour...", "Suche nach Updates..."},
	"about_update_failed":               {"Update check failed", "检查更新失败", "檢查更新失敗", "更新の確認に失敗しました", "Échec de la recherche de mises à jour", "Updatesuche fehlgeschlagen"},
	"about_up_to_date":                  {"Up to date", "当前已是最新版本", "目前已是最新版本", "最新バージョンです", "À jour", "Aktuell"},
	"about_skipped":                     {"Skipped version %s", "已跳过版本 %s", "已略過版本 %s", "バージョン %s をスキップしました", "Version %s ignorée", "Version %s übersprungen"},
	"about_new_version":                 {"New version %s available", "发现新版本 %s", "發現新版本 %s", "新しいバージョン %s があります", "Nouvelle version %s disponible", "Neue Version %s verfügbar"},
	"msg_update_failed":                 {"Could not check for updates:\n%s", "无法检查更新：\n%s", "無法檢查更新：\n%s", "更新を確認できませんでした:\n%s", "Impossible de rechercher les mises à jour :\n%s", "Updates konnten nicht gesucht werden:\n%s"},
	"msg_up_to_date":                    {"AltCmd %s is up to date.", "当前已是最新版本 %s。", "目前已是最新版本 %s。", "AltCmd %s は最新バージョンです。", "AltCmd %s est à jour.", "AltCmd %s ist aktuell."},
	"msg_skipped":                       {"Version %s was skipped. You will be notified about the next release.", "版本 %s 已跳过，检测到下一个新版本时会再次提醒。", "版本 %s 已略過，發現下一個新版本時會再次通知。", "バージョン %s をスキップしました。次のリリース時に通知します。", "La version %s a été ignorée. Vous serez averti de la prochaine version.", "Version %s wurde übersprungen. Bei der nächsten Version werden Sie erneut benachrichtigt."},
	"msg_save_skipped":                  {"Could not save skipped version:\n%s", "无法保存跳过版本设置：\n%s", "無法儲存略過版本設定：\n%s", "スキップしたバージョンを保存できませんでした:\n%s", "Impossible d’enregistrer la version ignorée :\n%s", "Übersprungene Version konnte nicht gespeichert werden:\n%s"},
	"msg_new_version":                   {"AltCmd %s is available (current version %s).\n\nChoose Yes to open GitHub and download it.\nChoose No to skip this version and be notified about the next one.\n\nAltCmd does not download or install updates automatically.\nExit AltCmd before running the downloaded version.", "发现新版本 AltCmd %s（当前版本 %s）。\n\n选择“是”打开 GitHub 网站升级。\n选择“否”跳过此版本，下个版本再提醒。\n\n程序不会自动下载或安装更新。\n下载后请先退出当前 AltCmd，再运行新版本。", "有新版本 AltCmd %s（目前版本 %s）。\n\n選擇「是」開啟 GitHub 下載。\n選擇「否」略過此版本，下個版本再通知。\n\nAltCmd 不會自動下載或安裝更新。\n執行下載的新版本前，請先結束目前的 AltCmd。", "AltCmd %s が利用可能です（現在のバージョン: %s）。\n\n「はい」で GitHub を開いてダウンロードします。\n「いいえ」でこのバージョンをスキップし、次のリリース時に通知します。\n\n更新は自動でダウンロード・インストールされません。\nダウンロードしたバージョンを実行する前に AltCmd を終了してください。", "AltCmd %s est disponible (version actuelle : %s).\n\nChoisissez Oui pour ouvrir GitHub et le télécharger.\nChoisissez Non pour ignorer cette version et être averti de la suivante.\n\nAltCmd ne télécharge ni n’installe les mises à jour automatiquement.\nQuittez AltCmd avant de lancer la version téléchargée.", "AltCmd %s ist verfügbar (aktuelle Version %s).\n\nWählen Sie Ja, um GitHub zu öffnen und die Version herunterzuladen.\nWählen Sie Nein, um diese Version zu überspringen und bei der nächsten benachrichtigt zu werden.\n\nAltCmd lädt oder installiert Updates nicht automatisch.\nBeenden Sie AltCmd, bevor Sie die heruntergeladene Version starten."},
	"msg_open_download_failed":          {"Could not open download page:\n%s", "打开下载页面失败：\n%s", "無法開啟下載頁面：\n%s", "ダウンロードページを開けませんでした:\n%s", "Impossible d’ouvrir la page de téléchargement :\n%s", "Downloadseite konnte nicht geöffnet werden:\n%s"},
	"msg_open_github_failed":            {"Could not open GitHub page:\n%s", "打开 GitHub 页面失败：\n%s", "無法開啟 GitHub 頁面：\n%s", "GitHub ページを開けませんでした:\n%s", "Impossible d’ouvrir la page GitHub :\n%s", "GitHub-Seite konnte nicht geöffnet werden:\n%s"},
	"msg_clipboard_failed":              {"Copy failed: %s", "复制失败：%s", "複製失敗：%s", "コピーに失敗しました: %s", "Échec de la copie : %s", "Kopieren fehlgeschlagen: %s"},
	"msg_group_copied":                  {"Group number copied to clipboard", "群号已复制到剪贴板", "群號已複製到剪貼簿", "グループ番号をクリップボードにコピーしました", "Numéro du groupe copié", "Gruppennummer in die Zwischenablage kopiert"},
}

type languageOption struct {
	code string
	key  string
}

var supportedLanguages = []languageOption{
	{languageEnglish, "language_en"},
	{languageSimplified, "language_zh_cn"},
	{languageTraditional, "language_zh_tw"},
	{languageJapanese, "language_ja"},
	{languageFrench, "language_fr"},
	{languageGerman, "language_de"},
}

func normalizeLanguage(language string) string {
	value := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(language, "_", "-")))
	switch {
	case value == "en" || strings.HasPrefix(value, "en-"):
		return languageEnglish
	case value == "zh-cn" || value == "zh-sg" || strings.Contains(value, "hans"):
		return languageSimplified
	case value == "zh-tw" || value == "zh-hk" || value == "zh-mo" || strings.Contains(value, "hant"):
		return languageTraditional
	case value == "zh":
		return languageSimplified
	case value == "ja" || strings.HasPrefix(value, "ja-"):
		return languageJapanese
	case value == "fr" || strings.HasPrefix(value, "fr-"):
		return languageFrench
	case value == "de" || strings.HasPrefix(value, "de-"):
		return languageGerman
	}
	return ""
}

func languageIndex(language string) int {
	switch normalizeLanguage(language) {
	case languageSimplified:
		return 1
	case languageTraditional:
		return 2
	case languageJapanese:
		return 3
	case languageFrench:
		return 4
	case languageGerman:
		return 5
	default:
		return 0
	}
}

func tr(language, key string) string {
	if values, ok := translations[key]; ok {
		return values[languageIndex(language)]
	}
	return key
}

func languageFromWindowsLangID(langID uint16) string {
	switch langID {
	case 0x0404, 0x0C04, 0x1404:
		return languageTraditional
	case 0x0804, 0x1004:
		return languageSimplified
	}
	switch langID & 0x03ff {
	case 0x0004:
		return languageSimplified
	case 0x0007:
		return languageGerman
	case 0x0009:
		return languageEnglish
	case 0x000c:
		return languageFrench
	case 0x0011:
		return languageJapanese
	default:
		return languageEnglish
	}
}

func detectSystemLanguage() string {
	languageID, _, _ := procGetUserDefaultUILanguage.Call()
	if languageID == 0 {
		return languageEnglish
	}
	return languageFromWindowsLangID(uint16(languageID))
}

func configuredOrSystemLanguage(language string) string {
	if normalized := normalizeLanguage(language); normalized != "" {
		return normalized
	}
	return detectSystemLanguage()
}

func (a *app) currentLanguage() string {
	if a == nil {
		return languageEnglish
	}
	if configured := normalizeLanguage(a.cfg.Language); configured != "" {
		return configured
	}
	if configured := normalizeLanguage(a.language); configured != "" {
		return configured
	}
	return languageEnglish
}

func languageDisplayName(language, uiLanguage string) string {
	for _, option := range supportedLanguages {
		if option.code == language {
			return tr(uiLanguage, option.key)
		}
	}
	return tr(uiLanguage, "language_system")
}
