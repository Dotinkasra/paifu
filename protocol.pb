
protocol.protolq"c
NotifyRoomGameStart
game_url (	
connect_token (	
	game_uuid (	
location (	"{
NotifyMatchGameStart
game_url (	
connect_token (	
	game_uuid (	
match_mode_id (
location (	"¬
NotifyRoomPlayerReady

account_id (
ready (A
account_list (2+.lq.NotifyRoomPlayerReady.AccountReadyState
seq (6
AccountReadyState

account_id (
ready ("‘
NotifyRoomPlayerDressing

account_id (
dressing (G
account_list (21.lq.NotifyRoomPlayerDressing.AccountDressingState
seq (<
AccountDressingState

account_id (
dressing ("¨
NotifyRoomPlayerUpdate
owner_id (
robot_count ('
player_list (2.lq.PlayerGameView
seq ("
robots (2.lq.PlayerGameView
	positions ("
NotifyRoomKickOut"Z
NotifyFriendStateChange
	target_id (,
active_state (2.lq.AccountActiveState"M
NotifyFriendViewChange
	target_id ( 
base (2.lq.PlayerBaseView"R
NotifyFriendChange

account_id (
type (
friend (2
.lq.Friend"R
NotifyNewFriendApply

account_id (

apply_time (

removed_id ("X
NotifyClientMessage"
sender (2.lq.PlayerBaseView
type (
content (	"8
NotifyAccountUpdate!
update (2.lq.AccountUpdate"
NotifyAnotherLogin"
NotifyAccountLogout"ñ
NotifyAnnouncementUpdateD
update_list (2/.lq.NotifyAnnouncementUpdate.AnnouncementUpdate4
AnnouncementUpdate
lang (	
platform (	"'
NotifyNewMail
mail (2.lq.Mail"(
NotifyDeleteMail
mail_id_list (",
NotifyReviveCoinUpdate

has_gained ("r
NotifyDailyTaskUpdate$

progresses (2.lq.TaskProgress
max_daily_task_count (
refresh_count ("@
NotifyActivityTaskUpdate$

progresses (2.lq.TaskProgress"F
NotifyActivityPeriodTaskUpdate$

progresses (2.lq.TaskProgress"E
NotifyAccountRandomTaskUpdate$

progresses (2.lq.TaskProgress"N
NotifyActivitySegmentTaskUpdate+

progresses (2.lq.SegmentTaskProgress"ª
NotifyActivityUpdate7
list (2).lq.NotifyActivityUpdate.FeedActivityDataÈ
FeedActivityData
activity_id (

feed_count (X
friend_receive_data (2;.lq.NotifyActivityUpdate.FeedActivityData.CountWithTimeDataU
friend_send_data (2;.lq.NotifyActivityUpdate.FeedActivityData.CountWithTimeDataI

gift_inbox (25.lq.NotifyActivityUpdate.FeedActivityData.GiftBoxData<
CountWithTimeData
count (
last_update_time (r
GiftBoxData

id (
item_id (
count (
from_account_id (
time (
received ("Ø
 NotifyAccountChallengeTaskUpdate$

progresses (2.lq.TaskProgress
level (
refresh_count (
match_count (
	ticket_id (
rewarded_season ("
NotifyNewComment"
NotifyRollingNotice"
NotifyMaintainNotice"
NotifyGiftSendRefresh"3
NotifyShopUpdate
	shop_info (2.lq.ShopInfo"
NotifyIntervalUpdate"∑
NotifyVipLevelChange

gift_limit (
friend_max_count (
zhp_free_refresh_limit (
zhp_cost_refresh_limit (
buddy_bonus (
record_collect_limit (";
NotifyServerSetting$
settings (2.lq.ServerSettings"‹
NotifyPayResult

pay_result (
order_id (	
goods_id (
new_month_ticket (;
resource_modify (2".lq.NotifyPayResult.ResourceModify:
ResourceModify

id (
count (
final ("y
NotifyCustomContestAccountMsg
	unique_id (

account_id (
sender (	
content (	
verified ("±
NotifyCustomContestSystemMsg
	unique_id (
type (
uuid (	2

game_start (2.lq.CustomizedContestGameStart.
game_end (2.lq.CustomizedContestGameEnd"!
NotifyMatchTimeout
sid (	" 
NotifyMatchFailed
sid (	"<
NotifyCustomContestState
	unique_id (
state ("T
NotifyActivityChange$
new_activities (2.lq.Activity
end_activities ("H
NotifyAFKResult
type (
ban_end_time (
	game_uuid (	"
NotifyLoginQueueFinished"∏
NotifyGameFinishRewardV2
mode_id (>
level_change (2(.lq.NotifyGameFinishRewardV2.LevelChange<
match_chest (2'.lq.NotifyGameFinishRewardV2.MatchChestB
main_character (2*.lq.NotifyGameFinishRewardV2.MainCharacterB
character_gift (2*.lq.NotifyGameFinishRewardV2.CharacterGift(
badges (2.lq.BadgeAchieveProgress^
LevelChange 
origin (2.lq.AccountLevel
final (2.lq.AccountLevel
type (q

MatchChest
chest_id (
origin (
final (
	is_graded (
rewards (2.lq.RewardSlot8
MainCharacter
level (
exp (
add (N
CharacterGift
origin (
final (
add (
	is_graded ("§
NotifyActivityRewardV2B
activity_reward (2).lq.NotifyActivityRewardV2.ActivityRewardF
ActivityReward
activity_id (
rewards (2.lq.RewardSlot"é
NotifyActivityPointV2@
activity_points (2'.lq.NotifyActivityPointV2.ActivityPoint3
ActivityPoint
activity_id (
point ("†
NotifyLeaderboardPointV2I
leaderboard_points (2-.lq.NotifyLeaderboardPointV2.LeaderboardPoint9
LeaderboardPoint
leaderboard_id (
point ("1
NotifySeerReport
report (2.lq.SeerBrief"<
NotifyConnectionShutdown
reason (
close_at ("Q
Error
code (

u32_params (

str_params (	

json_param (	"%
Wrapper
name (	
data ("@
NetworkEndpoint
family (	
address (	
port ("
	ReqCommon"%
	ResCommon
error (2	.lq.Error"O
ResAccountUpdate
error (2	.lq.Error!
update (2.lq.AccountUpdate"(
AntiAddiction
online_duration ("
HighestHuRecord
fanshu (
doranum (
title (	
hands (	
ming (	
hupai (	
title_id ("∂
AccountMahjongStatistic
final_position_counts (>
recent_round (2(.lq.AccountMahjongStatistic.RoundSummary8
	recent_hu (2%.lq.AccountMahjongStatistic.HuSummary'

highest_hu (2.lq.HighestHuRecordG
recent_20_hu_summary (2).lq.AccountMahjongStatistic.Liqi20SummaryG
recent_10_hu_summary (2).lq.AccountMahjongStatistic.LiQi10SummaryE
recent_10_game_result (2&.lq.AccountMahjongStatistic.GameResultd
RoundSummary
total_count (

rong_count (

zimo_count (
fangchong_count (M
	HuSummary
total_count (
dora_round_count (
	total_fan (Z
Liqi20Summary
total_count (
total_lidora_count (
average_hu_point (>
LiQi10Summary
total_xuanshang (
total_fanshu (/

GameResult
rank (
final_point ("ä
AccountStatisticData
mahjong_category (
game_category (.
	statistic (2.lq.AccountMahjongStatistic
	game_type (")
AccountLevel

id (
score ("M
ViewSlot
slot (
item_id (
type (
item_id_list ("[

FavoriteHu
category (
type (
hu (2.lq.HighestHuRecord
mode ("ø
Account

account_id (
nickname (	

login_time (
logout_time (
room_id ()
anti_addiction (2.lq.AntiAddiction
title (
	signature (	
email	 (	
email_verify
 (
gold (
diamond (
	avatar_id (
vip (
birthday (
phone (	
phone_verify (5
platform_diamond (2.lq.Account.PlatformDiamond
level (2.lq.AccountLevel 
level3 (2.lq.AccountLevel
avatar_frame (
skin_ticket (<
platform_skin_ticket (2.lq.Account.PlatformSkinTicket
verified (4
challenge_levels (2.lq.Account.ChallengeLevel
frozen_state (7
achievement_count (2.lq.Account.AchievementCount
loading_image (#
favorite_hu" (2.lq.FavoriteHu!
badges# (2.lq.Account.Badge,
PlatformDiamond

id (
count (/
PlatformSkinTicket

id (
count (=
ChallengeLevel
season (
level (
rank (/
AchievementCount
rare (
count (D
Badge

id (
achieved_time (
achieved_counter ("-
AccountOwnerData
unlock_characters ("Ö
AccountUpdate4
	numerical (2!.lq.AccountUpdate.NumericalUpdate4
	character (2!.lq.AccountUpdate.CharacterUpdate
bag (2.lq.BagUpdate8
achievement (2#.lq.AccountUpdate.AchievementUpdate#
shilian (2.lq.AccountShiLian5

daily_task (2!.lq.AccountUpdate.DailyTaskUpdate,
title (2.lq.AccountUpdate.TitleUpdate
new_recharged_list (3
activity_task	 (2.lq.AccountUpdate.TaskUpdate8
activity_flip_task
 (2.lq.AccountUpdate.TaskUpdate:
activity_period_task (2.lq.AccountUpdate.TaskUpdate:
activity_random_task (2.lq.AccountUpdate.TaskUpdate;
	challenge (2(.lq.AccountUpdate.AccountChallengeUpdate8
ab_match (2&.lq.AccountUpdate.AccountABMatchUpdate+
activity (2.lq.AccountActivityUpdateB
activity_segment_task (2#.lq.AccountUpdate.SegmentTaskUpdate9
month_ticket (2#.lq.AccountUpdate.MonthTicketUpdate=
main_character (2%.lq.AccountUpdate.MainCharacterUpdate,
badge (2.lq.AccountUpdate.BadgeUpdate,
NumericalUpdate

id (
final (w
CharacterUpdate!

characters (2.lq.Character
skins (
finished_endings (
rewarded_endings (X
AchievementUpdate+

progresses (2.lq.AchievementProgress
rewarded_group (J
DailyTaskUpdate$

progresses (2.lq.TaskProgress
	task_list (8
TitleUpdate

new_titles (
remove_titles (E

TaskUpdate$

progresses (2.lq.TaskProgress
	task_list (∏
AccountChallengeUpdate$

progresses (2.lq.TaskProgress
level (
refresh_count (
match_count (
	ticket_id (
	task_list (
rewarded_season (˝
AccountABMatchUpdate
match_id (
match_count (
buy_in_count (
point (
rewarded (J
match_max_point (21.lq.AccountUpdate.AccountABMatchUpdate.MatchPoint
quit (-

MatchPoint
match_id (
point (S
SegmentTaskUpdate+

progresses (2.lq.SegmentTaskProgress
	task_list (<
MonthTicketUpdate
end_time (
last_pay_time (<
MainCharacterUpdate
character_id (
skin_id (;
BadgeUpdate,

progresses (2.lq.BadgeAchieveProgress"£
ContestGameMetaData>
	type_list (2+.lq.ContestGameMetaData.ContestTypeZoneData
	rank_type (9
ContestTypeZoneData
zone (
contest_type ("t
GameMetaData
room_id (
mode_id (
contest_uid (-
contest_info (2.lq.ContestGameMetaData"Y
AccountPlayingGame
	game_uuid (	
category (
meta (2.lq.GameMetaData"8
RandomCharacter
character_id (
skin_id ("¢
AccountCacheView
cache_version (

account_id (
nickname (	

login_time (
logout_time (
	is_online (
room_id (
title (
	avatar_id	 (
vip
 (
level (2.lq.AccountLevel,
playing_game (2.lq.AccountPlayingGame 
level3 (2.lq.AccountLevel
avatar_frame (
verified (
ban_deadline (
comment_ban (
	ban_state ("÷
PlayerBaseView

account_id (
	avatar_id (
title (
nickname (	
level (2.lq.AccountLevel 
level3 (2.lq.AccountLevel
avatar_frame (
verified (
	is_banned	 ("¶
PlayerGameView

account_id (
	avatar_id (
title (
nickname (	
level (2.lq.AccountLevel 
	character (2.lq.Character 
level3 (2.lq.AccountLevel
avatar_frame (
verified	 (
views
 (2.lq.ViewSlot
team_id (
	team_name (	"#
GameSetting
emoji_switch ("ƒ
GameMode
mode (

ai (

extendinfo (	'
detail_rule (2.lq.GameDetailRule:
testing_environment (2.lq.GameTestingEnvironmentSet%
game_setting (2.lq.GameSetting"Y
GameTestingEnvironmentSet
paixing (

left_count (
field_spell_var ("ı
GameDetailRule

time_fixed (
time_add (

dora_count (
shiduan (

init_point (
fandian (
	can_jifei (
tianbian_value (
liqibang_value	 (
changbang_value
 (
noting_fafu_1 (
noting_fafu_2 (
noting_fafu_3 (
have_liujumanguan (
have_qieshangmanguan (
have_biao_dora (
have_gang_biao_dora ("
ming_dora_immediately_open (
have_li_dora (
have_gang_li_dora (
have_sifenglianda (
have_sigangsanle (
have_sijializhi (
have_jiuzhongjiupai (
have_sanjiahele (
have_toutiao (
have_helelianzhuang (
have_helezhongju (
have_tingpailianzhuang (
have_tingpaizhongju (
	have_yifa (
have_nanruxiru  (
jingsuanyuandian! (
shunweima_2" (
shunweima_3# (
shunweima_4$ (
bianjietishi% (
ai_level& (
have_zimosun' (
disable_multi_yukaman( (
fanfu) (
	guyi_mode* (

dora3_mode+ (
begin_open_mode, (
jiuchao_mode- (
	muyu_mode. (
	open_hand/ (
xuezhandaodi0 (
huansanzhang1 (
chuanma2 (
reveal_discard3 (
field_spell_mode4 (
zhanxing5 (
tianming_mode6 (
disable_leijiyiman< (
disable_double_yakuman> (!
disable_composite_yakuman? (
enable_shiti@ (
enable_nontsumo_liqiA (#
disable_double_wind_four_fuB (
disable_angang_guoshiC (
enable_renheD (%
enable_baopai_extend_settingsE (
yongchang_modeF (
hunzhiyiji_modeG (
wanxiangxiuluo_modeH (
beishuizhizhan_modeI ("√
Room
room_id (
owner_id (
mode (2.lq.GameMode
max_player_count (#
persons (2.lq.PlayerGameView

ready_list (

is_playing (
public_live (
robot_count	 (
tournament_id
 (
seq (
pre_rule (	"
robots (2.lq.PlayerGameView
	positions ("¡
GameEndResult-
players (2.lq.GameEndResult.PlayerItemÄ

PlayerItem
seat (
total_point (
part_point_1 (
part_point_2 (
grading_score (
gold ("M
GameConnectInfo
connect_token (	
	game_uuid (	
location (	"0
ItemGainRecord
item_id (
count ("d
ItemGainRecords
record_time (
limit_source_id (#
records (2.lq.ItemGainRecord"g
FakeRandomRecords
item_id (
special_item_id (

gain_count (
gain_history ("&
Item
item_id (
stack ("N
Bag
items (2.lq.Item.
daily_gain_record (2.lq.ItemGainRecords"b
	BagUpdate
update_items (2.lq.Item5
update_daily_gain_record (2.lq.ItemGainRecords"'

RewardSlot

id (
count ("M

OpenResult
reward (2.lq.RewardSlot
replace (2.lq.RewardSlot"ó
RewardPlusResult

id (
count (/
exchange (2.lq.RewardPlusResult.Exchange7
Exchange

id (
count (
exchange ("g
ExecuteReward
reward (2.lq.RewardSlot
replace (2.lq.RewardSlot
replace_count ("*
ExecuteResult

id (
count (",
I18nContext
lang (	
context (	"•
Mail
mail_id (
state (
take_attachment (
title (	
content (	#
attachments (2.lq.RewardSlot
create_time (
expire_time (
reference_id	 (#

title_i18n
 (2.lq.I18nContext%
content_i18n (2.lq.I18nContext
template_id ("m
AchievementProgress

id (
counter (
achieved (
rewarded (
achieved_time ("d
BadgeAchieveProgress

id (
counter (
achieved_counter (
achieved_time ("ó
AccountStatisticByGameMode
mode (
game_count_sum (
game_final_position (
	fly_count (
gold_earn_sum (
round_count_sum (

dadian_sum (>
	round_end (2+.lq.AccountStatisticByGameMode.RoundEndData
ming_count_sum	 (
liqi_count_sum
 (
xun_count_sum (
highest_lianzhuang (
score_earn_sum (<

rank_score (2(.lq.AccountStatisticByGameMode.RankScore)
RoundEndData
type (
sum (;
	RankScore
rank (
	score_sum (
count ("4
AccountStatisticByFan
fan_id (
sum ("l
AccountFanAchieved
mahjong_category (&
fan (2.lq.AccountStatisticByFan
liujumanguan ("∑
AccountDetailStatistic1
	game_mode (2.lq.AccountStatisticByGameMode&
fan (2.lq.AccountStatisticByFan
liujumanguan (,
fan_achieved (2.lq.AccountFanAchieved"j
 AccountDetailStatisticByCategory
category (4
detail_statistic (2.lq.AccountDetailStatistic"—

AccountDetailStatisticV29
friend_room_statistic (2.lq.AccountDetailStatisticB
rank_statistic (2*.lq.AccountDetailStatisticV2.RankStatistic]
customized_contest_statistic (27.lq.AccountDetailStatisticV2.CustomizedContestStatistic;
leisure_match_statistic (2.lq.AccountDetailStatisticR
challenge_match_statistic (2/.lq.AccountDetailStatisticV2.ChallengeStatistic<
activity_match_statistic (2.lq.AccountDetailStatistic6
ab_match_statistic (2.lq.AccountDetailStatisticΩ
RankStatisticL
total_statistic (23.lq.AccountDetailStatisticV2.RankStatistic.RankDataL
month_statistic (23.lq.AccountDetailStatisticV2.RankStatistic.RankData
month_refresh_time (Û
RankData7
all_level_statistic (2.lq.AccountDetailStatisticZ
level_data_list (2A.lq.AccountDetailStatisticV2.RankStatistic.RankData.RankLevelDataR
RankLevelData

rank_level (-
	statistic (2.lq.AccountDetailStatistic¢
CustomizedContestStatistic3
total_statistic (2.lq.AccountDetailStatistic3
month_statistic (2.lq.AccountDetailStatistic
month_refresh_time (Í
ChallengeStatistic.

all_season (2.lq.AccountDetailStatisticT
season_data_list (2:.lq.AccountDetailStatisticV2.ChallengeStatistic.SeasonDataN

SeasonData
	season_id (-
	statistic (2.lq.AccountDetailStatistic"-
AccountShiLian
step (
state ("´
ClientDeviceInfo
platform (	
hardware (	

os (	

os_version (	

is_browser (
software (	
sale_platform (	
hardware_vendor (	
model_number	 (	
screen_width
 (
screen_height (

user_agent (	
screen_type (
	device_id (	"6
ClientVersionInfo
resource (	
package (	"P
Announcement

id (
title (	
content (	
header_image (	"v
TaskProgress

id (
counter (
achieved (
rewarded (
failed (
rewarded_time ("Z

GameConfig
category (
mode (2.lq.GameMode
meta (2.lq.GameMetaData"P
RPGState
player_damaged (
monster_damaged (
monster_seq ("–
RPGActivity
activity_id (
last_show_uuid (	
last_played_uuid (	#
current_state (2.lq.RPGState%
last_show_state (2.lq.RPGState
received_rewards	 (
last_show_id
 ("»
ActivityArenaData
	win_count (

lose_count (
activity_id (

enter_time (
daily_enter_count (
daily_enter_time (
max_win_count (
total_win_count ("™
FeedActivityData
activity_id (

feed_count (C
friend_receive_data (2&.lq.FeedActivityData.CountWithTimeData@
friend_send_data (2&.lq.FeedActivityData.CountWithTimeData4

gift_inbox (2 .lq.FeedActivityData.GiftBoxData<
CountWithTimeData
count (
last_update_time (r
GiftBoxData

id (
item_id (
count (
from_account_id (
time (
received ("î
SegmentTaskProgress

id (
counter (
achieved (
rewarded (
failed (
reward_count (
achieved_count ("Y
MineActivityData
	dig_point (2	.lq.Point
map (2.lq.MineReward

id ("¸
AccountActivityUpdate'
	mine_data (2.lq.MineActivityData!
rpg_data (2.lq.RPGActivity'
	feed_data (2.lq.ActivityFeedData'
	spot_data (2.lq.ActivitySpotData4
friend_gift_data (2.lq.ActivityFriendGiftData-
upgrade_data (2.lq.ActivityUpgradeData/

gacha_data (2.lq.ActivityGachaUpdateData3
simulation_data (2.lq.ActivitySimulationData3
combining_data	 (2.lq.ActivityCombiningLQData-
village_data
 (2.lq.ActivityVillageData/
festival_data (2.lq.ActivityFestivalData+
island_data (2.lq.ActivityIslandData)

story_data (2.lq.ActivityStoryData0
choose_up_data (2.lq.ActivityChooseUpData0
simulation_v2_data (2.lq.SimulationV2Data)

shoot_data (2.lq.ActivityShootData";
ActivityCombiningWorkbench
craft_id (
pos ("ﬁ
ActivityCombiningMenuData

menu_group (<
	generated (2).lq.ActivityCombiningMenuData.MenuRequireB
multi_generated (2).lq.ActivityCombiningMenuData.MenuRequire+
MenuRequire
level (
count ("á
ActivityCombiningOrderData

id (
pos (

unlock_day (
char_id (
finished_craft_id (
craft_id ("˘
ActivityCombiningLQData
activity_id (1
	workbench (2.lq.ActivityCombiningWorkbench.
orders (2.lq.ActivityCombiningOrderData3
recycle_bin (2.lq.ActivityCombiningWorkbench
unlocked_craft (
daily_bonus_count ("9
ActivityCombiningPoolData
group (
count ("Ó
ActivityCombiningData
activity_id (1
	workbench (2.lq.ActivityCombiningWorkbench.
orders (2.lq.ActivityCombiningOrderData3
recycle_bin (2.lq.ActivityCombiningWorkbench+
menu (2.lq.ActivityCombiningMenuData
current_order_id (2
bonus (2#.lq.ActivityCombiningData.BonusData
unlocked_craft (1

craft_pool	 (2.lq.ActivityCombiningPoolData1

order_pool
 (2.lq.ActivityCombiningPoolData/
	BonusData
count (
update_time ("*
VillageReward

id (
count ("U
VillageBuildingData

id (!
reward (2.lq.VillageReward
workers ("é
VillageTripData
start_round (
dest_id (!
reward (2.lq.VillageReward
level (#
info (2.lq.VillageTargetInfo"6
VillageTaskData

id (
completed_count ("l
VillageTargetInfo
nickname (	
avatar (
avatar_frame (
title (
verified ("¨
ActivityVillageData
activity_id (*
	buildings (2.lq.VillageBuildingData!
trip (2.lq.VillageTripData"
tasks (2.lq.VillageTaskData
round ("5
TimeCounterData
count (
update_time (";
SignedTimeCounterData
count (
update_time ("D
FestivalProposalData

id (
proposal_id (
pos ("Æ
ActivityFestivalData
activity_id (
level (/
proposal_list (2.lq.FestivalProposalData

event_list (-

buy_record (2.lq.SignedTimeCounterData"æ
SimulationV2Data
activity_id (*
season (2.lq.SimulationV2SeasonData
highest_score ((
upgrade (2.lq.SimulationV2Ability

event_pool (
season_count ("]
IslandBagItemData

id (
pos (
rotate (
goods_id (
price ("Q
IslandBagData

id (
matrix (	$
items (2.lq.IslandBagItemData"G
IslandGoodsData
goods_id (
count (
update_time ("z
IslandZoneData

id (0
currency_used (2.lq.SignedTimeCounterData*
goods_records (2.lq.IslandGoodsData"{
ActivityIslandData
activity_id (
zone (
bags (2.lq.IslandBagData!
zones (2.lq.IslandZoneData"¿
ActivityFeedData
activity_id (

feed_count (C
friend_receive_data (2&.lq.ActivityFeedData.CountWithTimeData@
friend_send_data (2&.lq.ActivityFeedData.CountWithTimeData4

gift_inbox (2 .lq.ActivityFeedData.GiftBoxData
max_inbox_id (<
CountWithTimeData
count (
last_update_time (r
GiftBoxData

id (
item_id (
count (
from_account_id (
time (
received ("ç
UnlockedStoryData
story_id (
finished_ending (
rewarded_ending (
finish_rewarded (
all_finish_rewarded ("W
ActivityStoryData
activity_id (-
unlocked_story (2.lq.UnlockedStoryData"N
ActivityProgressRewardData
activity_id (
rewarded_progresses ("`
ActivityChooseUpData
activity_id (
chest_id (
	selection (
is_end ("Œ
ActivityFriendGiftData
activity_id (
max_inbox_id (B
receive_data (2,.lq.ActivityFriendGiftData.CountWithTimeData?
	send_data (2,.lq.ActivityFriendGiftData.CountWithTimeData:

gift_inbox (2&.lq.ActivityFriendGiftData.GiftBoxDataT
CountWithTimeData
count (
last_update_time (
send_friend_id (r
GiftBoxData

id (
item_id (
count (
from_account_id (
time (
received ("•
ActivityUpgradeData
activity_id (2
groups (2".lq.ActivityUpgradeData.LevelGroup
received_level (-

LevelGroup
group_id (
level ("(
GachaRecord

id (
count ("I
ActivityGachaData
activity_id (
gained (2.lq.GachaRecord"e
ActivityGachaUpdateData
activity_id (
gained (2.lq.GachaRecord
remain_count ("N
#ActivitySimulationGameRecordMessage
type (
args (
xun ("©
ActivitySimulationGameRecord
round (
seats (
uuid (	

start_time (
scores (9
messages (2'.lq.ActivitySimulationGameRecordMessage"É
ActivitySimulationDailyContest
day (

characters (1
records (2 .lq.ActivitySimulationGameRecord
round ("f
ActivitySimulationTrainRecord
time (
modify_stats (
final_stats (
type ("Œ
ActivitySimulationData
activity_id (
stats (
stamina_update_time (9
daily_contest (2".lq.ActivitySimulationDailyContest8
train_records (2!.lq.ActivitySimulationTrainRecord"±
ActivitySpotData
activity_id (,
spots (2.lq.ActivitySpotData.SpotDataZ
SpotData
	unique_id (
rewarded (
unlocked_ending (
unlocked ("ç
AccountActiveState

account_id (

login_time (
logout_time (
	is_online ('
playing (2.lq.AccountPlayingGame"a
Friend 
base (2.lq.PlayerBaseView%
state (2.lq.AccountActiveState
remark (	"
Point	
x (	
y ("K

MineReward
point (2	.lq.Point
	reward_id (
received ("O
GameLiveUnit
	timestamp (
action_category (
action_data ("4
GameLiveSegment!
actions (2.lq.GameLiveUnit"=
GameLiveSegmentUri

segment_id (
segment_uri (	"ç
GameLiveHead
uuid (	

start_time (#
game_config (2.lq.GameConfig#
players (2.lq.PlayerGameView
	seat_list ("(
GameNewRoundState
seat_states ("
GameEndAction
state ("
GameNoopAction"
CommentItem

comment_id (
	timestamp (%
	commenter (2.lq.PlayerBaseView
content (	
	is_banned ("â
RollingNotice
content (	

start_time (
end_time (
repeat_interval (
repeat_time (
repeat_type ("'
MaintainNotice
maintain_time ("q
BillingGoods

id (	
name (	
desc (	
icon (	
resource_id (
resource_count ("<
BillShortcut

id (
count (
	dealPrice ("u
BillingProduct
goods (2.lq.BillingGoods
currency_code (	
currency_price (
sort_weight ("§
	Character
charid (
level (
exp (
views (2.lq.ViewSlot
skin (
is_upgraded (
extra_emoji (
rewarded_level ("&
	BuyRecord

id (
count (" 
ZHPShop
goods ("
buy_records (2.lq.BuyRecord.
free_refresh (2.lq.ZHPShop.RefreshCount.
cost_refresh (2.lq.ZHPShop.RefreshCount,
RefreshCount
count (
limit ("F
MonthTicketInfo

id (
end_time (
last_pay_time ("Ä
ShopInfo
zhp (2.lq.ZHPShop"
buy_records (2.lq.BuyRecord
last_refresh_time (G
selected_package_records (2%.lq.ShopInfo.SelectedPackageBuyRecordR
SelectedPackageBuyRecord

package_id ("
buy_records (2.lq.BuyRecord">
ChangeNicknameRecord
from (	

to (	
time ("û
ServerSettings+
payment_setting (2.lq.PaymentSetting0
payment_setting_v2 (2.lq.PaymentSettingV2-
nickname_setting (2.lq.NicknameSetting"4
NicknameSetting
enable (
	nicknames (	"Ì
PaymentSettingV2
open_payment (B
payment_platforms (2'.lq.PaymentSettingV2.PaymentSettingUnitÜ
PaymentMaintain

start_time (
end_time (
goods_click_action (
goods_click_text (	
enabled_channel (	ı
PaymentSettingUnit
platform (	
is_show (
goods_click_action (
goods_click_text (	6
maintain (2$.lq.PaymentSettingV2.PaymentMaintain!
enable_for_frozen_account (

extra_data (	
enabled_channel (	"ﬂ
PaymentSetting
open_payment (
payment_info_show_type (
payment_info (	-
wechat (2.lq.PaymentSetting.WechatData-
alipay (2.lq.PaymentSetting.AlipayData\

WechatData
disable_create (
payment_source_platform (
enable_credit (E

AlipayData
disable_create (
payment_source_platform (",
AccountSetting
key (
value ("h
	ChestData
chest_id (
total_open_count (
consume_count (
face_black_count ("t
ChestDataV2
chest_id (
total_open_count (
face_black_count (
ticket_face_black_count ("d
	FaithData
faith_id (
total_open_count (
consume_count (
modify_count ("«
CustomizedContestBase
	unique_id (

contest_id (
contest_name (	
state (

creator_id (
create_time (

start_time (
finish_time (
open	 (
contest_type
 (
public_notice (	
check_state (
checking_name (	
	rank_type (
show_team_rank ("C
CustomizedContestExtend
	unique_id (
public_notice (	"Ù
CustomizedContestAbstract
	unique_id (

contest_id (
contest_name (	
state (

creator_id (
create_time (

start_time (
finish_time (
open	 (
public_notice
 (	
contest_type ("˘
CustomizedContestDetail
	unique_id (

contest_id (
contest_name (	
state (

creator_id (
create_time (

start_time (
finish_time (
open	 (
	rank_rule
 (
	game_mode (2.lq.GameMode
private_notice (	
observer_switch (
emoji_switch (
contest_type (
disable_broadcast (
signup_start_time (
signup_end_time (
signup_type (

auto_match (
	rank_type (
show_team_rank ("}
CustomizedContestPlayerReport
	rank_rule (
rank (
point (

game_ranks (
total_game_count ("Ñ

RecordGame
uuid (	

start_time (
end_time (
config (2.lq.GameConfig,
accounts (2.lq.RecordGame.AccountInfo!
result (2.lq.GameEndResult*
robots (2.lq.RecordGame.AccountInfo
standard_rule (ç
AccountInfo

account_id (
seat (
nickname (	
	avatar_id ( 
	character (2.lq.Character
title (
level (2.lq.AccountLevel 
level3 (2.lq.AccountLevel
avatar_frame	 (
verified
 (
views (2.lq.ViewSlot"≥
RecordListEntry
version (
uuid (	

start_time (
end_time (
tag (
subtag ('
players (2.lq.RecordPlayerResult
standard_rule ("∞
RecordPlayerResult
rank (

account_id (
nickname (	
level (2.lq.AccountLevel 
level3 (2.lq.AccountLevel
seat (

pt (
point (
max_hu_type	 (
action_liqi
 (
action_rong (
action_zimo (
action_chong (
verified ("Ä
CustomizedContestGameStart4
players (2#.lq.CustomizedContestGameStart.Item,
Item

account_id (
nickname (	"ë
CustomizedContestGameEnd2
players (2!.lq.CustomizedContestGameEnd.ItemA
Item

account_id (
nickname (	
total_point ("S
Activity
activity_id (

start_time (
end_time (
type (	"4
ExchangeRecord
exchange_id (
count ("^
ActivityAccumulatedPointData
activity_id (
point (
gained_reward_list ("l
ActivityRankPointData
leaderboard_id (
point (
gained_reward (
gainable_time ("π
GameRoundHuData(
hupai (2.lq.GameRoundHuData.HuPai%
fans (2.lq.GameRoundHuData.Fan
score (
xun (
title_id (
fan_sum (
fu_sum (
yakuman_count (
biao_dora_count	 (
red_dora_count
 (
li_dora_count (
babei_count (
xuan_shang_count (
pai_left_count (1
HuPai
tile (	
seat (
liqi (-
Fan

id (
count (
fan ("R
GameRoundPlayerFangChongInfo
seat (
tile (	
pai_left_count ("ò
GameRoundPlayerResult
type (
hands (	
ming (	
	liqi_type (
is_fulu (
is_liujumanguan (
lian_zhuang (
hu (2.lq.GameRoundHuData4

fangchongs	 (2 .lq.GameRoundPlayerFangChongInfo
liqi_fangchong
 (
liqi_failed ("Y
GameRoundPlayer
score (
rank ()
result (2.lq.GameRoundPlayerResult"R
GameRoundSnapshot

ju (
ben ($
players (2.lq.GameRoundPlayer"ª
GameFinalSnapshot
uuid (	
state (
category (
mode (2.lq.GameMode
meta (2.lq.GameMetaData=
calculate_param (2$.lq.GameFinalSnapshot.CalculateParam
create_time (

start_time (
finish_time	 (-
seats
 (2.lq.GameFinalSnapshot.GameSeat%
rounds (2.lq.GameRoundSnapshot)
account_views (2.lq.PlayerGameView8
final_players (2!.lq.GameFinalSnapshot.FinalPlayer/
afk_info (2.lq.GameFinalSnapshot.AFKInfo'
robot_views (2.lq.PlayerGameViewS
CalculateParam

init_point (
jingsuanyuandian (
rank_points (à
GameSeat
type (

account_id (,
notify_endpoint (2.lq.NetworkEndpoint
client_address (	
is_connected (Å
FinalPlayer
seat (
total_point (
part_point_1 (
part_point_2 (
grading_score (
gold (E
AFKInfo
deal_tile_count (
moqie_count (
seat ("Z
RecordCollectedData
uuid (	
remarks (	

start_time (
end_time ("í

ContestDetailRule

init_point (
fandian (
	can_jifei (
tianbian_value (
liqibang_value	 (
changbang_value
 (
noting_fafu_1 (
noting_fafu_2 (
noting_fafu_3 (
have_liujumanguan (
have_qieshangmanguan (
have_biao_dora (
have_gang_biao_dora ("
ming_dora_immediately_open (
have_li_dora (
have_gang_li_dora (
have_sifenglianda (
have_sigangsanle (
have_sijializhi (
have_jiuzhongjiupai (
have_sanjiahele (
have_toutiao (
have_helelianzhuang (
have_helezhongju (
have_tingpailianzhuang (
have_tingpaizhongju (
	have_yifa (
have_nanruxiru  (
jingsuanyuandian! (
shunweima_2" (
shunweima_3# (
shunweima_4$ (
bianjietishi% (
ai_level& (
have_zimosun' (
disable_multi_yukaman( (
	guyi_mode) (
disable_leijiyiman* (

dora3_mode+ (
xuezhandaodi, (
huansanzhang- (
chuanma. (
disable_double_yakuman> (!
disable_composite_yakuman? (
enable_shiti@ (
enable_nontsumo_liqiA (#
disable_double_wind_four_fuB (
disable_angang_guoshiC (
enable_renheD (%
enable_baopai_extend_settingsE (
fanfuF ("≥
ContestDetailRuleV2(
	game_rule (2.lq.ContestDetailRule5

extra_rule (2!.lq.ContestDetailRuleV2.ExtraRule;
	ExtraRule
required_level (
max_game_count ("´
GameRuleSetting

round_type (
shiduan (

dora_count (
thinking_type (
use_detail_rule (/
detail_rule_v2 (2.lq.ContestDetailRuleV2"≠
RecordTingPaiInfo
tile (	
haveyi (
yiman (
count (

fu (
biao_dora_count (

yiman_zimo (

count_zimo (
fu_zimo	 ("m
RecordNoTilePlayerInfo
tingpai (
hand (	$
tings (2.lq.RecordTingPaiInfo
liuman ("À
RecordHuleInfo
hand (	
ming (	
hu_tile (	
seat (
zimo (
qinjia (
liqi (
doras (	
li_doras	 (	
yiman
 (
count (.
fans (2 .lq.RecordHuleInfo.RecordFanInfo

fu (
point_zimo_qin (
point_zimo_xian (
title_id (
	point_sum (
dadian (
is_jue_zhang (
xun (
	ting_type (
	ting_mian ((
RecordFanInfo
val (

id ("B
RecordHulesInfo
seat (!
hules (2.lq.RecordHuleInfo"-
RecordLiujuInfo
seat (
type ("U
RecordNoTileInfo
liujumanguan (+
players (2.lq.RecordNoTilePlayerInfo"r
RecordLiqiInfo
seat (
score (
is_w (
is_zhen_ting (
xun (

is_success ("W
RecordGangInfo
seat (
type (
pai (	
is_dora (
xun ("S
RecordBaBeiInfo
seat (
is_zi_mo (
is_chong (
is_bei ("O
RecordPeiPaiInfo

dora_count (
r_dora_count (
	bei_count ("´
RecordRoundInfo
name (	
chang (

ju (
ben (
scores (&

liqi_infos (2.lq.RecordLiqiInfo&

gang_infos (2.lq.RecordGangInfo*
peipai_infos	 (2.lq.RecordPeiPaiInfo(
babai_infos
 (2.lq.RecordBaBeiInfo'

hules_info (2.lq.RecordHulesInfo'

liuju_info (2.lq.RecordLiujuInfo*
no_tile_info (2.lq.RecordNoTileInfo.
xiuluo_hules_info (2.lq.RecordHulesInfo"@
RecordAnalysisedData(
round_infos (2.lq.RecordRoundInfo"<
VoteData
activity_id (
vote (
count ("V
ActivityBuffData
buff_id (
level (
count (
update_time ("ñ
AccountResourceSnapshot=
bag_item (2+.lq.AccountResourceSnapshot.BagItemSnapshot>
currency (2,.lq.AccountResourceSnapshot.CurrencySnapshot8
title (2).lq.AccountResourceSnapshot.TitleSnapshotA

used_title (2-.lq.AccountResourceSnapshot.UsedTitleSnapshot
currency_convert (X
BagItemSnapshot
resource_id (
resource_count (
resource_version (?
CurrencySnapshot
currency_id (
currency_count (#
TitleSnapshot

title_list (%
UsedTitleSnapshot
title_id ("ÿ
AccountCharacterSnapshot
created_characters ()
removed_characters (2.lq.Character*
modified_characters (2.lq.CharacterJ
main_character (22.lq.AccountCharacterSnapshot.MainCharacterSnapshot9
skins (2*.lq.AccountCharacterSnapshot.SkinsSnapshotG
hidden_characters (2,.lq.AccountCharacterSnapshot.HiddenCharacter-
MainCharacterSnapshot
character_id ("
SkinsSnapshot
	skin_list (&
HiddenCharacter
hidden_list ("¡
AccountMailRecord
created_mails (9
removed_mails (2".lq.AccountMailRecord.MailSnapshot:
modified_mails (2".lq.AccountMailRecord.MailSnapshotù
MailSnapshot
mail_id (
reference_id (
create_time (
expire_time (
take_attachment (#
attachments (2.lq.RewardSlot"≤
AccountAchievementSnapshot-
achievements (2.lq.AchievementProgressL
rewarded_group (24.lq.AccountAchievementSnapshot.RewardedGroupSnapshotB
version (21.lq.AccountAchievementSnapshot.AchievementVersion,
RewardedGroupSnapshot
rewarded_id (%
AchievementVersion
version ("È
AccountMiscSnapshot!

faith_data (2.lq.FaithDataK
vip_reward_gained (20.lq.AccountMiscSnapshot.AccountVIPRewardSnapshot/
vip (2".lq.AccountMiscSnapshot.AccountVIP
	shop_info (2.lq.ShopInfoH
month_ticket (22.lq.AccountMiscSnapshot.AccountMonthTicketSnapshot>
	recharged (2+.lq.AccountMiscSnapshot.AccountRechargeInfoM
month_ticket_v2 (24.lq.AccountMiscSnapshot.AccountMonthTicketSnapshotV2,
AccountVIPRewardSnapshot
rewarded (r
MonthTicketInfo

id (
end_time (
last_pay_time (
record_start_time (
history (V
AccountMonthTicketSnapshot8
tickets (2'.lq.AccountMiscSnapshot.MonthTicketInfo

AccountVIP
vip (¨
AccountRechargeInfoK
records (2:.lq.AccountMiscSnapshot.AccountRechargeInfo.RechargeRecord
has_data (6
RechargeRecord
level (
recharge_time (s
AccountMonthTicketSnapshotV2
end_time (
last_pay_time (
record_start_time (
history ("/
AccountGiftCodeRecord
used_gift_code (	"ñ
AccSn-
resource (2.lq.AccountResourceSnapshot/
	character (2.lq.AccountCharacterSnapshot#
mail (2.lq.AccountMailRecord3
achievement (2.lq.AccountAchievementSnapshot%
misc (2.lq.AccountMiscSnapshot,
	gift_code (2.lq.AccountGiftCodeRecord"=
AccSnDa

account_id (
time (
snapshot ("e
TransparentData
method (	
data (
session (	#
remote (2.lq.NetworkEndpoint"9
QuestionnaireReward
resource_id (
count ("»
QuestionnaireDetail

id (

version_id (
effective_time_start (
effective_time_end ((
rewards (2.lq.QuestionnaireReward
banner_title (	
title (	
announcement_title (	
announcement_content	 (	

final_text
 (	,
	questions (2.lq.QuestionnaireQuestion
type ("‹
QuestionnaireQuestion

id (
title (	
describe (	
type (	
sub_type (	9
options (2(.lq.QuestionnaireQuestion.QuestionOption
option_random_sort (
require (

max_choice	 (A
next_question
 (2*.lq.QuestionnaireQuestion.NextQuestionData

matrix_row (	 
option_random_sort_index (C
QuestionOption
label (	
value (	
allow_input (ª
NextQuestionData
target_question_id (W

conditions
 (2C.lq.QuestionnaireQuestion.NextQuestionData.QuestionconditionWrapperD
QuestionCondition
question_id (

op (	
values (	l
QuestionconditionWrapperP

conditions (2<.lq.QuestionnaireQuestion.NextQuestionData.QuestionCondition"À
QuestionnaireBrief

id (

version_id (
effective_time_start (
effective_time_end ((
rewards (2.lq.QuestionnaireReward
banner_title (	
title (	
type ("X

SeerReport
uuid (	
events (2.lq.SeerEvent
rounds (2.lq.SeerRound"\
	SeerEvent
record_index (

seer_index (%

recommends (2.lq.SeerRecommend"F
SeerRecommend
seat ('
predictions (2.lq.SeerPrediction"/
SeerPrediction
action (
score ("Y
	SeerRound
chang (

ju (
ben ($
player_scores (2.lq.SeerScore")
	SeerScore
seat (
rating ("x
	SeerBrief
uuid (	
state (
expire_time ($
player_scores (2.lq.SeerScore
create_time ("
SimulationV2SeasonData
round ((
ability (2.lq.SimulationV2Ability+
effect_list (2.lq.SimulationV2Effect$
match (2.lq.SimulationV2Match$
event (2.lq.SimulationV2Event3
event_history (2.lq.SimulationV2EventHistory&
record (2.lq.SimulationV2Record
total_score (2
match_history	 (2.lq.SimulationV2MatchRecord"_
SimulationV2PlayerRecord

id (
main (
score (
rank (
seat ("W
SimulationV2MatchRecord-
players (2.lq.SimulationV2PlayerRecord
round ("5
SimulationV2EventHistory

id (
round ("∂
SimulationV2Event

id (D

selections (20.lq.SimulationV2Event.SimulationV2EventSelection

next_round (∫
SimulationV2EventSelection

id (Y
results (2H.lq.SimulationV2Event.SimulationV2EventSelection.SimulationV2EventResult5
SimulationV2EventResult

id (
weight ("V
SimulationV2Ability
luk (
tec (
ins (
int (
res ("<
SimulationV2Buff

id (
round (
store (" 
SimulationV2Effect

id ("]
SimulationV2MatchInfo
chang (

ju (
ben (
gong (
remain ("r
SimulationV2Record
hu_count (
chong_count (

highest_hu (
rank (
round_count ("Ê
SimulationV2MatchHistory
type (
remain (
score_modify (@
round_start (2+.lq.SimulationV2MatchHistory.RoundStartArgs7
riichi (2'.lq.SimulationV2MatchHistory.RiichiArgs3
fulu (2%.lq.SimulationV2MatchHistory.FuluArgs3
hule (2%.lq.SimulationV2MatchHistory.HuleArgs<
	push_ting (2).lq.SimulationV2MatchHistory.PushTingArgs<
	find_ting	 (2).lq.SimulationV2MatchHistory.FindTingArgs5
liuju
 (2&.lq.SimulationV2MatchHistory.LiujuArgs5
story (2&.lq.SimulationV2MatchHistory.StoryArgss
RoundStartArgs'
info (2.lq.SimulationV2MatchInfo
scores (
ting (
effected_buff_list (

RiichiArgs
seat (4
FuluArgs
seat (
ting (
fulu (l
HuleArgs
seat (
zimo (

chong_seat (
point (
fan (
score_modify (*
PushTingArgs
seat (
ting (,
FindTingArgs
seat (
target (
	LiujuArgs
ting (
	StoryArgs
story_id ("“
SimulationV2Match'
info (2.lq.SimulationV2MatchInfo9
players (2(.lq.SimulationV2Match.SimulationV2Player-
history (2.lq.SimulationV2MatchHistory
rank (
is_match_end ()
actions (2.lq.SimulationActionData'
	buff_list	 (2.lq.SimulationV2Buff
is_first_round
 (
last_event_remain (
effected_buff_list (
triggered_story (…
SimulationV2Player

id (
main (
ting (
score (
fulu (
riichi (
	find_ting (
seat	 (
con_push_ting
 (
con_keep_ting (
ippatsu ("Æ
SimulationActionData
type (9
riichi (2).lq.SimulationActionData.ActionRiichiData5
hule (2'.lq.SimulationActionData.ActionHuleData5
fulu (2'.lq.SimulationActionData.ActionFuluData@
discard_tile (2*.lq.SimulationActionData.ActionDiscardData>
	deal_tile (2+.lq.SimulationActionData.ActionDealTileData 
ActionRiichiData
seat (√
ActionHuleData>
hule (20.lq.SimulationActionData.ActionHuleData.HuleInfoq
HuleInfo
fan (
zimo (
point (
oya (
player (
chong (
toutiao (
ActionFuluData
seat (1
ActionDiscardData
seat (
riichi ("
ActionDealTileData
seat ("∏
ActivityShootValueChange<
level (2-.lq.ActivityShootValueChange.Uint32ValueDirty0
enemies (2.lq.ActivityShootEnemyInfoDirtyC
rewarded_ids (2-.lq.ActivityShootValueChange.RewardArrayDirty0
Uint32ValueDirty
value (
dirty (5
RewardArrayDirty

reward_ids (
dirty ("Y
ActivityShootEnemyInfoDirty
dirty (+
enemies (2.lq.ActivityShootEnemyInfo"z
ActivityShootData
activity_id (
level (+
enemies (2.lq.ActivityShootEnemyInfo
rewarded_ids ("H
ActivityShootEnemyInfo
group_id (
enemy_id (

hp ("[
ResConnectionInfo
error (2	.lq.Error,
client_endpoint (2.lq.NetworkEndpoint"K
ResFetchQueueInfo
error (2	.lq.Error
remain (
rank ("-
ReqOpenidCheck
type (
token (	"£
ReqSignupAccount
account (	
password (	
code (	
type ($
device (2.lq.ClientDeviceInfo
client_version_string (	
tag (	",
ResSignupAccount
error (2	.lq.Error"™
ReqLogin
account (	
password (	
	reconnect ($
device (2.lq.ClientDeviceInfo

random_key (	-
client_version (2.lq.ClientVersionInfo
gen_access_token (
currency_platforms (
type	 (
version
 (
client_version_string (	
tag (	"©
ResLogin
error (2	.lq.Error

account_id (
account (2.lq.Account&
	game_info (2.lq.GameConnectInfo
has_unread_announcement (
access_token (	
signup_time (
is_id_card_authed (
country	 (	
logined_version
 (
rewarded_version ("5
ReqPrepareLogin
access_token (	
type ("h
ResFastLogin
error (2	.lq.Error&
	game_info (2.lq.GameConnectInfo
room (2.lq.Room"À
ReqEmailLogin
email (	
password (	
	reconnect ($
device (2.lq.ClientDeviceInfo

random_key (	
client_version (	
gen_access_token (
currency_platforms ("3
ReqBindAccount
account (	
password (	"8
ReqCreatePhoneVerifyCode
phone (	
usage ("8
ReqCreateEmailVerifyCode
email (	
usage ("9
ReqVerifyCodeForSecure
code (	
	operation ("H
ResVerfiyCodeForSecure
error (2	.lq.Error
secure_token (	"_
ReqBindPhoneNumber
code (	
phone (	
password (	
multi_bind_version ("E
ReqUnbindPhoneNumber
code (	
phone (	
password (	"G
ResFetchPhoneLoginBind
error (2	.lq.Error
phone_login ("+
ReqCreatePhoneLoginBind
password (	"=
ReqBindEmail
email (	
code (	
password (	"U
ReqModifyPassword
new_password (	
old_password (	
secure_token (	"W
ReqOauth2Auth
type (
code (	
uid (	
client_version_string (	"?
ResOauth2Auth
error (2	.lq.Error
access_token (	"4
ReqOauth2Check
type (
access_token (	"?
ResOauth2Check
error (2	.lq.Error
has_account ("‹
ReqOauth2Signup
type (
access_token (	
email (	
advertise_str (	$
device (2.lq.ClientDeviceInfo-
client_version (2.lq.ClientVersionInfo
client_version_string (	
tag (	"+
ResOauth2Signup
error (2	.lq.Error"£
ReqOauth2Login
type (
access_token (	
	reconnect ($
device (2.lq.ClientDeviceInfo

random_key (	-
client_version (2.lq.ClientVersionInfo
gen_access_token (
currency_platforms (
version	 (
client_version_string
 (	
tag (	"$
ReqDMMPreLogin

finish_url (	"=
ResDMMPreLogin
error (2	.lq.Error
	parameter (	"
	ReqLogout"%
	ResLogout
error (2	.lq.Error"+
ReqHeatBeat
no_operation_counter (")
ReqSearchAccountByEidLobby
eid ("J
ResSearchAccountbyEidLobby
error (2	.lq.Error

account_id (" 
ReqLoginBeat
contract (	"F
ReqJoinMatchQueue

match_mode (
client_version_string (	")
ReqCancelMatchQueue

match_mode ("$
ReqAccountInfo

account_id ("`
ResAccountInfo
error (2	.lq.Error
account (2.lq.Account
room (2.lq.Room"I
ReqCreateNickname
nickname (	
advertise_str (	
tag (	":
ReqModifyNickname
nickname (	
use_item_id ("%
ReqModifyBirthday
birthday ("?
ResSelfRoom
error (2	.lq.Error
room (2.lq.Room"V
ResFetchGamingInfo
error (2	.lq.Error&
	game_info (2.lq.GameConnectInfo"á
ReqCreateRoom
player_count (
mode (2.lq.GameMode
public_live (
client_version_string (	
pre_rule (	"A
ResCreateRoom
error (2	.lq.Error
room (2.lq.Room"=
ReqJoinRoom
room_id (
client_version_string (	"?
ResJoinRoom
error (2	.lq.Error
room (2.lq.Room"
ReqRoomReady
ready ("#
ReqRoomDressing
dressing ("
ReqRoomStart"
ReqRoomKickPlayer

id ("$
ReqModifyRoom
robot_count ("#
ReqAddRoomRobot
position ("$
ReqChangeAvatar
	avatar_id ("-
ReqAccountStatisticInfo

account_id ("ò
ResAccountStatisticInfo
error (2	.lq.Error0
statistic_data (2.lq.AccountStatisticData1
detail_data (2.lq.AccountDetailStatisticV2"π
ResAccountChallengeRankInfo
error (2	.lq.ErrorB
season_info (2-.lq.ResAccountChallengeRankInfo.ChallengeRank<
ChallengeRank
season (
rank (
level ("H
ResAccountCharacterInfo
error (2	.lq.Error
unlock_list ("+
ReqShopPurchase
type (	

id ("N
ResShopPurchase
error (2	.lq.Error!
update (2.lq.AccountUpdate"A
ReqGameRecord
	game_uuid (	
client_version_string (	"g
ResGameRecord
error (2	.lq.Error
head (2.lq.RecordGame
data (
data_url (	"?
ReqGameRecordList
start (
count (
type ("g
ResGameRecordList
error (2	.lq.Error
total_count (#
record_list (2.lq.RecordGame"è
ReqGameRecordListV2
tag (

begin_time (
end_time (
ranks (
modes (
max_hu_type (

level_mode ("é
ResGameRecordListV2
error (2	.lq.Error
iterator (	
iterator_expire (
actual_begin_time (
actual_end_time ("8
ReqNextGameRecordList
iterator (	
count ("ï
ResNextGameRecordList
error (2	.lq.Error
next ($
entries (2.lq.RecordListEntry
iterator_expire (
next_end_time ("Ç
ResCollectedGameRecordList
error (2	.lq.Error,
record_list (2.lq.RecordCollectedData
record_collect_limit (")
ReqGameRecordsDetail
	uuid_list (	"U
ResGameRecordsDetail
error (2	.lq.Error#
record_list (2.lq.RecordGame"+
ReqGameRecordsDetailV2
	uuid_list (	"X
ResGameRecordsDetailV2
error (2	.lq.Error$
entries (2.lq.RecordListEntry"`
ReqAddCollectedGameRecord
uuid (	
remarks (	

start_time (
end_time ("5
ResAddCollectedGameRecord
error (2	.lq.Error",
ReqRemoveCollectedGameRecord
uuid (	"8
ResRemoveCollectedGameRecord
error (2	.lq.Error"D
#ReqChangeCollectedGameRecordRemarks
uuid (	
remarks (	"?
#ResChangeCollectedGameRecordRemarks
error (2	.lq.Error"#
ReqLevelLeaderboard
type ("¨
ResLevelLeaderboard
error (2	.lq.Error+
items (2.lq.ResLevelLeaderboard.Item
	self_rank (;
Item

account_id (
level (2.lq.AccountLevel")
ReqChallangeLeaderboard
season ("¥
ResChallengeLeaderboard
error (2	.lq.Error/
items (2 .lq.ResChallengeLeaderboard.Item
	self_rank (;
Item

account_id (
level (
nickname (	"@
ReqMutiChallengeLevel
account_id_list (
season ("ã
ResMutiChallengeLevel
error (2	.lq.Error-
items (2.lq.ResMutiChallengeLevel.Item)
Item

account_id (
level (",
ReqMultiAccountId
account_id_list ("U
ResMultiAccountBrief
error (2	.lq.Error#
players (2.lq.PlayerBaseView"v
ResFriendList
error (2	.lq.Error
friends (2
.lq.Friend
friend_max_count (
friend_count ("ö
ResFriendApplyList
error (2	.lq.Error3
applies (2".lq.ResFriendApplyList.FriendApply5
FriendApply

account_id (

apply_time ("#
ReqApplyFriend
	target_id ("9
ReqHandleFriendApply
	target_id (
method ("$
ReqRemoveFriend
	target_id ("A
ReqSearchAccountByPattern
search_next (
pattern (	"u
ResSearchAccountByPattern
error (2	.lq.Error
is_finished (
match_accounts (
	decode_id (")
ReqAccountList
account_id_list ("T
ResAccountStates
error (2	.lq.Error&
states (2.lq.AccountActiveState"*
ReqSearchAccountById

account_id ("T
ResSearchAccountById
error (2	.lq.Error"
player (2.lq.PlayerBaseView"<

ResBagInfo
error (2	.lq.Error
bag (2.lq.Bag" 
ReqUseBagItem
item_id ("F
ReqOpenManualItem
item_id (
count (
	select_id ("9
ReqOpenRandomRewardItem
item_id (
count ("T
ResOpenRandomRewardItem
error (2	.lq.Error
results (2.lq.OpenResult"'
ReqOpenAllRewardItem
item_id ("Q
ResOpenAllRewardItem
error (2	.lq.Error
results (2.lq.OpenResult""
ReqComposeShard
item_id ("6
ReqFetchAnnouncement
lang (	
platform (	"u
ResAnnouncement
error (2	.lq.Error'
announcements (2.lq.Announcement
sort (
	read_list ("@
ResMailInfo
error (2	.lq.Error
mails (2.lq.Mail"
ReqReadMail
mail_id (" 
ReqDeleteMail
mail_id ("$
ReqTakeAttachment
mail_id ("4
 ReqReceiveAchievementGroupReward
group_id ("g
 ResReceiveAchievementGroupReward
error (2	.lq.Error)
execute_reward (2.lq.ExecuteReward"5
ReqReceiveAchievementReward
achievement_id ("b
ResReceiveAchievementReward
error (2	.lq.Error)
execute_reward (2.lq.ExecuteReward"õ
ResFetchAchievementRate
error (2	.lq.Error9
rate (2+.lq.ResFetchAchievementRate.AchievementRate+
AchievementRate

id (
rate ("o
ResAchievement
error (2	.lq.Error+

progresses (2.lq.AchievementProgress
rewarded_group ("<
ResTitleList
error (2	.lq.Error

title_list ("
ReqUseTitle
title ("
ReqBuyShiLian
type ("2
ReqUpdateClientValue
key (
value ("ë
ResClientValue
error (2	.lq.Error'
datas (2.lq.ResClientValue.Value
recharged_count (#
Value
key (
value ("6
ReqClientMessage
	timestamp (
message (	"(
ReqCurrentMatchInfo
	mode_list ("¶
ResCurrentMatchInfo
error (2	.lq.Error9
matches (2(.lq.ResCurrentMatchInfo.CurrentMatchInfo:
CurrentMatchInfo
mode_id (
playing_count ("·
ReqUserComplain
	target_id (
type (
content (	
	game_uuid (	5

round_info (2!.lq.ReqUserComplain.GameRoundInfoR
GameRoundInfo
chang (

ju (
ben (
seat (
xun ("I
ReqReadAnnouncement
announcement_id (
announcement_list ("A
ResReviveCoinInfo
error (2	.lq.Error

has_gained ("û
ResDailyTask
error (2	.lq.Error$

progresses (2.lq.TaskProgress
has_refresh_count (
max_daily_task_count (
refresh_count ("&
ReqRefreshDailyTask
task_id ("j
ResRefreshDailyTask
error (2	.lq.Error"
progress (2.lq.TaskProgress
refresh_count ("
ReqUseGiftCode
code (	"K
ResUseGiftCode
error (2	.lq.Error
rewards (2.lq.RewardSlot"U
ResUseSpecialGiftCode
error (2	.lq.Error"
rewards (2.lq.ExecuteReward"H
ReqSendClientMessage
	target_id (
type (
content (	"$
ReqGameLiveInfo
	game_uuid (	"Ø
ResGameLiveInfo
error (2	.lq.Error
left_start_seconds (#
	live_head (2.lq.GameLiveHead(
segments (2.lq.GameLiveSegmentUri
now_millisecond ("D
ReqGameLiveLeftSegment
	game_uuid (	
last_segment_id ("™
ResGameLiveLeftSegment
error (2	.lq.Error

live_state ((
segments (2.lq.GameLiveSegmentUri
now_millisecond (
segment_end_millisecond ("$
ReqGameLiveList
	filter_id ("P
ResGameLiveList
error (2	.lq.Error#
	live_list (2.lq.GameLiveHead"D
ResCommentSetting
error (2	.lq.Error
comment_allow ("0
ReqUpdateCommentSetting
comment_allow ("(
ReqFetchCommentList
	target_id ("u
ResFetchCommentList
error (2	.lq.Error
comment_allow (
comment_id_list (
last_read_id ("D
ReqFetchCommentContent
	target_id (
comment_id_list ("U
ResFetchCommentContent
error (2	.lq.Error!
comments (2.lq.CommentItem"5
ReqLeaveComment
	target_id (
content (	":
ReqDeleteComment
	target_id (
delete_list ("'
ReqUpdateReadComment
read_id ("T
ResFetchRollingNotice
error (2	.lq.Error!
notice (2.lq.RollingNotice"V
ResFetchMaintainNotice
error (2	.lq.Error"
notice (2.lq.MaintainNotice"%
ReqFetchRollingNotice
lang (	">
ResServerTime
server_time (
error (2	.lq.Error"0
ReqPlatformBillingProducts

shelves_id ("\
ResPlatformBillingProducts
error (2	.lq.Error$
products (2.lq.BillingProduct"ã
ReqCreateBillingOrder
goods_id (
payment_platform (
client_type (

account_id (
client_version_string (	"C
ResCreateBillingOrder
error (2	.lq.Error
order_id (	"T
ReqSolveGooglePlayOrder
inapp_purchase_data (	
inapp_data_signature (	"h
ReqSolveGooglePlayOrderV3
order_id (	
transaction_id (	
token (	

account_id (",
ReqCancelGooglePlayOrder
order_id (	"ä
ReqCreateWechatNativeOrder
goods_id (
client_type (

account_id (

account_ip (	
client_version_string (	"_
ResCreateWechatNativeOrder
error (2	.lq.Error
qrcode_buffer (	
order_id (	"á
ReqCreateWechatAppOrder
goods_id (
client_type (

account_id (

account_ip (	
client_version_string (	"ë
ResCreateWechatAppOrder
error (2	.lq.ErrorM
call_wechat_app_param (2..lq.ResCreateWechatAppOrder.CallWechatAppParamå
CallWechatAppParam
appid (	
	partnerid (	
prepayid (	
package (	
noncestr (	
	timestamp (	
sign (	"ü
ReqCreateAlipayOrder
goods_id (
client_type (

account_id (
alipay_trade_type (	

return_url (	
client_version_string (	"D
ResCreateAlipayOrder
error (2	.lq.Error

alipay_url (	"t
ReqCreateAlipayScanOrder
goods_id (
client_type (

account_id (
client_version_string (	"n
ResCreateAlipayScanOrder
error (2	.lq.Error
qrcode_buffer (	
order_id (	
qr_code (	"s
ReqCreateAlipayAppOrder
goods_id (
client_type (

account_id (
client_version_string (	"G
ResCreateAlipayAppOrder
error (2	.lq.Error

alipay_url (	"†
ReqCreateJPCreditCardOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"H
ResCreateJPCreditCardOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateJPPaypalOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateJPPaypalOrder
error (2	.lq.Error
order_id (	"ò
ReqCreateJPAuOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"@
ResCreateJPAuOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateJPDocomoOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateJPDocomoOrder
error (2	.lq.Error
order_id (	"û
ReqCreateJPWebMoneyOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"F
ResCreateJPWebMoneyOrder
error (2	.lq.Error
order_id (	"û
ReqCreateJPSoftbankOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"F
ResCreateJPSoftbankOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateJPPayPayOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateJPPayPayOrder
error (2	.lq.Error
order_id (	"G
ReqFetchJPCommonCreditCardOrder
order_id (	

account_id (";
ResFetchJPCommonCreditCardOrder
error (2	.lq.Error"ô
ReqCreateJPGMOOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"A
ResCreateJPGMOOrder
error (2	.lq.Error
order_id (	"Ñ
ReqCreateYostarOrder
goods_id (
client_type (

account_id (

order_type (
client_version_string (	"B
ResCreateYostarOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateENPaypalOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateENPaypalOrder
error (2	.lq.Error
order_id (	"ô
ReqCreateENJCBOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"A
ResCreateENJCBOrder
error (2	.lq.Error
order_id (	"†
ReqCreateENMasterCardOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"H
ResCreateENMasterCardOrder
error (2	.lq.Error
order_id (	"ö
ReqCreateENVisaOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"B
ResCreateENVisaOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateENAlipayOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateENAlipayOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateKRPaypalOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateKRPaypalOrder
error (2	.lq.Error
order_id (	"ô
ReqCreateKRJCBOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"A
ResCreateKRJCBOrder
error (2	.lq.Error
order_id (	"†
ReqCreateKRMasterCardOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"H
ResCreateKRMasterCardOrder
error (2	.lq.Error
order_id (	"ö
ReqCreateKRVisaOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"B
ResCreateKRVisaOrder
error (2	.lq.Error
order_id (	"ú
ReqCreateKRAlipayOrder
goods_id (
client_type (

account_id (

return_url (	
access_token (	
client_version_string (	"D
ResCreateKRAlipayOrder
error (2	.lq.Error
order_id (	"m
ReqCreateDMMOrder
goods_id (

account_id (
client_type (
client_version_string (	"ª
ResCreateDmmOrder
error (2	.lq.Error
order_id (	
transaction_id (	
dmm_user_id (	
token (	
callback_url (	
request_time	 (	

dmm_app_id
 (	"ö
ReqCreateIAPOrder
goods_id (
client_type (

account_id (
access_token (	
debt_order_id (	
client_version_string (	"?
ResCreateIAPOrder
error (2	.lq.Error
order_id (	"m
ReqVerificationIAPOrder
order_id (	
transaction_id (	
receipt_data (	

account_id ("3
ResVerificationIAPOrder
error (2	.lq.Error"™
ReqCreateSteamOrder
language (	

account_id (
client_type (
goods_id (
steam_id (	
debt_order_id (	
client_version_string (	"\
ResCreateSteamOrder
error (2	.lq.Error
order_id (	
platform_order_id (	"b
ResRandomCharacter
error (2	.lq.Error
enabled (!
pool (2.lq.RandomCharacter"H
ReqRandomCharacter
enabled (!
pool (2.lq.RandomCharacter";
ReqVerifySteamOrder
order_id (	

account_id ("á
ReqCreateMyCardOrder
goods_id (
client_type (

account_id (
debt_order_id (	
client_version_string (	"U
ResCreateMyCardOrder
error (2	.lq.Error
	auth_code (	
order_id (	"<
ReqVerifyMyCardOrder
order_id (	

account_id ("á
ReqCreatePaypalOrder
goods_id (
client_type (

account_id (
debt_order_id (	
client_version_string (	"O
ResCreatePaypalOrder
error (2	.lq.Error
order_id (	
url (	"≥
ReqCreateXsollaOrder
goods_id (
client_type (

account_id (
payment_method (
debt_order_id (	
client_version_string (	

account_ip (	"O
ResCreateXsollaOrder
error (2	.lq.Error
order_id (	
url (	"L
ReqDeliverAA32Order

account_id (
nsa_id (	
	nsa_token (	"b
ReqOpenChest
chest_id (
count (

use_ticket (
choose_up_activity_id ("Ó
ResOpenChest
error (2	.lq.Error
results (2.lq.OpenResult
total_open_count (
faith_count (@
chest_replace_up (2&.lq.ResOpenChest.ChestReplaceCountData2
ChestReplaceCountData

id (
count ("6
ReqBuyFromChestShop
goods_id (
count ("m
ResBuyFromChestShop
error (2	.lq.Error
chest_id (
consume_count (
faith_count ("D
ResDailySignInInfo
error (2	.lq.Error
sign_in_days ("*
ReqDoActivitySignIn
activity_id ("≠
ResDoActivitySignIn
error (2	.lq.Error3
rewards (2".lq.ResDoActivitySignIn.RewardData
sign_in_count (0

RewardData
resource_id (
count ("∞
ResCharacterInfo
error (2	.lq.Error!

characters (2.lq.Character
skins (
main_character_id (
send_gift_count (
send_gift_limit (
finished_endings (
rewarded_endings (
character_sort	 (
hidden_characters
 (
other_character_sort ("U
ReqUpdateCharacterSort
sort (

other_sort (
hidden_characters (".
ReqChangeMainCharacter
character_id ("<
ReqChangeCharacterSkin
character_id (
skin ("M
ReqChangeCharacterView
character_id (
slot (
item_id ("+
ReqSetHiddenCharacter

chara_list ("L
ResSetHiddenCharacter
error (2	.lq.Error
hidden_characters ("Ü
ReqSendGiftToCharacter
character_id (.
gifts (2.lq.ReqSendGiftToCharacter.Gift&
Gift
item_id (
count ("N
ResSendGiftToCharacter
error (2	.lq.Error
level (
exp ("Z
ReqSellItem#
sells (2.lq.ReqSellItem.Item&
Item
item_id (
count ("u
ResCommonView
error (2	.lq.Error%
slots (2.lq.ResCommonView.Slot#
Slot
slot (
value ("2
ReqChangeCommonView
slot (
value ("c
ReqSaveCommonViews
views (2.lq.ViewSlot

save_index (
is_use (
name (	"
ReqCommonViews
index ("U
ResCommonViews
error (2	.lq.Error
views (2.lq.ViewSlot
name (	"™
ResAllcommonViews*
views (2.lq.ResAllcommonViews.Views
use (
error (2	.lq.ErrorB
Views
values (2.lq.ViewSlot
index (
name (	"!
ReqUseCommonView
index ("+
ReqUpgradeCharacter
character_id ("Q
ResUpgradeCharacter
error (2	.lq.Error 
	character (2.lq.Character"N
ReqFinishedEnding
character_id (
story_id (
	ending_id ("
ReqGMCommand
command (	"H
ResShopInfo
error (2	.lq.Error
	shop_info (2.lq.ShopInfo"‹
ReqBuyFromShop
goods_id (
count (*
	ver_price (2.lq.ReqBuyFromShop.Item*
	ver_goods (2.lq.ReqBuyFromShop.Item.
package_goods (2.lq.ReqBuyFromShop.Item!
Item

id (
count ("K
ResBuyFromShop
error (2	.lq.Error
rewards (2.lq.RewardSlot"0
ReqBuyFromZHP
goods_id (
count ("&
ReqPayMonthTicket
	ticket_id ("Z
ResPayMonthTicket
error (2	.lq.Error
resource_id (
resource_count ("<
ReqReshZHPShop
free_refresh (
cost_refresh ("G
ResRefreshZHPShop
error (2	.lq.Error
zhp (2.lq.ZHPShop"^
ResMonthTicketInfo
error (2	.lq.Error.
month_ticket_info (2.lq.MonthTicketInfo"0
ReqExchangeCurrency

id (
count ("S
ResServerSettings
error (2	.lq.Error$
settings (2.lq.ServerSettings"T
ResAccountSettings
error (2	.lq.Error$
settings (2.lq.AccountSetting"?
ReqUpdateAccountSettings#
setting (2.lq.AccountSetting"E
ResModNicknameTime
error (2	.lq.Error
last_mod_time ("Ô
ResMisc
error (2	.lq.Error
recharged_list ()
faiths (2.lq.ResMisc.MiscFaithData
verified_hidden (
verified_value ($
disable_room_random_bot_char (0
MiscFaithData
faith_id (
count ("'
ReqModifySignature
	signature (	"M
ResIDCardInfo
error (2	.lq.Error
	is_authed (
country (	"8
ReqUpdateIDCardInfo
fullname (	
card_no (	"C
ResVipReward
error (2	.lq.Error
gained_vip_levels ("Ù
ResFetchRefundOrder
error (2	.lq.Error1
orders (2!.lq.ResFetchRefundOrder.OrderInfo
clear_deadline ( 
message (2.lq.I18nContextV
	OrderInfo
success_time (
goods_id (
cleared (
order_id (	"%
ReqGainVipReward
	vip_level ("K
ReqFetchCustomizedContestList
start (
count (
lang (	"ö
ResFetchCustomizedContestList
error (2	.lq.Error+
contests (2.lq.CustomizedContestBase2
follow_contests (2.lq.CustomizedContestBase"6
!ReqFetchCustomizedContestAuthInfo
	unique_id ("U
!ResFetchCustomizedContestAuthInfo
error (2	.lq.Error
observer_level ("<
ReqEnterCustomizedContest
	unique_id (
lang (	"◊
ResEnterCustomizedContest
error (2	.lq.Error0
detail_info (2.lq.CustomizedContestDetail8
player_report (2!.lq.CustomizedContestPlayerReport
is_followed (
state (
is_admin ("8
#ReqFetchCustomizedContestOnlineInfo
	unique_id ("V
#ResFetchCustomizedContestOnlineInfo
error (2	.lq.Error
online_player ("H
$ReqFetchCustomizedContestByContestId

contest_id (
lang (	"u
$ResFetchCustomizedContestByContestId
error (2	.lq.Error3
contest_info (2.lq.CustomizedContestAbstract"N
ReqSignupCustomizedContest
	unique_id (
client_version_string (	"E
ResSignupCustomizedContest
error (2	.lq.Error
state ("M
ReqStartCustomizedContest
	unique_id (
client_version_string (	"-
ReqStopCustomizedContest
	unique_id ("5
 ReqJoinCustomizedContestChatRoom
	unique_id ("K
 ResJoinCustomizedContestChatRoom
error (2	.lq.Error
token (	"7
ReqSayChatMessage
content (	
	unique_id (":
%ReqFetchCustomizedContestGameLiveList
	unique_id ("f
%ResFetchCustomizedContestGameLiveList
error (2	.lq.Error#
	live_list (2.lq.GameLiveHead"`
$ReqFetchCustomizedContestGameRecords
	unique_id (

last_index (
	season_id ("y
$ResFetchCustomizedContestGameRecords
error (2	.lq.Error

next_index (#
record_list (2.lq.RecordGame"/
ReqTargetCustomizedContest
	unique_id ("M
ResActivityList
error (2	.lq.Error 

activities (2.lq.Activity"Ö
ResAccountActivityData
error (2	.lq.Error,
exchange_records (2.lq.ExchangeRecord,
task_progress_list (2.lq.TaskProgress@
accumulated_point_list (2 .lq.ActivityAccumulatedPointData1
rank_data_list (2.lq.ActivityRankPointData1
flip_task_progress_list (2.lq.TaskProgressC
sign_in_data (2-.lq.ResAccountActivityData.ActivitySignInDataD
richman_data (2..lq.ResAccountActivityData.ActivityRichmanData3
period_task_progress_list	 (2.lq.TaskProgress3
random_task_progress_list
 (2.lq.TaskProgress=
chest_up_data (2&.lq.ResAccountActivityData.ChestUpData<
sns_data (2*.lq.ResAccountActivityData.ActivitySNSData'
	mine_data (2.lq.MineActivityData!
rpg_data (2.lq.RPGActivity)

arena_data (2.lq.ActivityArenaData'
	feed_data (2.lq.FeedActivityData;
segment_task_progress_list (2.lq.SegmentTaskProgress"
vote_records (2.lq.VoteData'
	spot_data (2.lq.ActivitySpotData4
friend_gift_data (2.lq.ActivityFriendGiftData-
upgrade_data (2.lq.ActivityUpgradeData/

gacha_data (2.lq.ActivityGachaUpdateData3
simulation_data (2.lq.ActivitySimulationData3
combining_data (2.lq.ActivityCombiningLQData-
village_data (2.lq.ActivityVillageData/
festival_data (2.lq.ActivityFestivalData+
island_data (2.lq.ActivityIslandData)

story_data (2.lq.ActivityStoryData0
choose_up_data (2.lq.ActivityChooseUpData<
progress_reward_data  (2.lq.ActivityProgressRewardData)

shoot_data! (2.lq.ActivityShootData[
ActivitySignInData
activity_id (
sign_in_count (
last_sign_in_time (8
BuffData
type (
remain (
effect (ø
ActivityRichmanData
activity_id (
location (
finished_count (
chest_position (
	bank_save (
exp (1
buff (2#.lq.ResAccountActivityData.BuffData(
ChestUpData

id (
count ([
ActivitySNSData
blog (2.lq.SNSBlog
liked_id (
reply (2.lq.SNSReply"(
SNSBlog

id (
	read_time ("*
SNSReply

id (

reply_time ("=
ReqExchangeActivityItem
exchange_id (
count ("^
ResExchangeActivityItem
error (2	.lq.Error)
execute_reward (2.lq.ExecuteReward"*
ReqCompleteActivityTask
task_id ("1
ReqCompleteActivityTaskBatch
	task_list ("7
"ReqCompletePeriodActivityTaskBatch
	task_list ("-
ReqReceiveActivityFlipTask
task_id ("E
ResReceiveActivityFlipTask
count (
error (2	.lq.Error">
ReqCompleteSegmentTaskReward
task_id (
count ("\
ResCompleteSegmentTaskReward
error (2	.lq.Error"
rewards (2.lq.ExecuteReward"/
ReqFetchActivityFlipInfo
activity_id ("T
ResFetchActivityFlipInfo
rewards (
count (
error (2	.lq.Error"O
%ReqGainAccumulatedPointActivityReward
activity_id (
	reward_id ("N
ReqGainMultiPointActivityReward
activity_id (
reward_id_list ("6
ReqFetchRankPointLeaderboard
leaderboard_id ("‰
ResFetchRankPointLeaderboard
error (2	.lq.Error4
items (2%.lq.ResFetchRankPointLeaderboard.Item
last_refresh_time (Y
Item

account_id (
rank ( 
view (2.lq.PlayerBaseView
point ("E
ReqGainRankPointReward
leaderboard_id (
activity_id (")
ReqRichmanNextMove
activity_id ("î
ResRichmanNextMove.
paths (2.lq.ResRichmanNextMove.PathData
dice (
location (
finished_count (
step (-
buff (2.lq.ResRichmanNextMove.BuffData
	bank_save (
chest_position (
exp	 (
bank_save_add
 (
error (2	.lq.ErrorT

RewardData
resource_id (
count (
origin_count (
type (`
PathData
location (2
rewards (2!.lq.ResRichmanNextMove.RewardData
events (8
BuffData
type (
remain (
effect (":
ReqRichmanSpecialMove
activity_id (
step ("*
ReqRichmanChestInfo
activity_id ("á
ResRichmanChestInfo/
items (2 .lq.ResRichmanChestInfo.ItemData
error (2	.lq.Error%
ItemData

id (
count ("-
ReqCreateGameObserveAuth
	game_uuid (	"U
ResCreateGameObserveAuth
error (2	.lq.Error
token (	
location (	"*
ReqRefreshGameObserveAuth
token (	"B
ResRefreshGameObserveAuth
error (2	.lq.Error
ttl ("T
ResActivityBuff
error (2	.lq.Error'
	buff_list (2.lq.ActivityBuffData")
ReqUpgradeActivityBuff
buff_id ("L
ReqUpgradeActivityLevel
activity_id (
group (
count ("W
ResUpgradeActivityLevel
error (2	.lq.Error"
rewards (2.lq.ExecuteReward"6
ReqReceiveUpgradeActivityReward
activity_id ("_
ResReceiveUpgradeActivityReward
error (2	.lq.Error"
rewards (2.lq.ExecuteReward"0
ReqReceiveAllActivityGift
activity_id ("Ù
ResReceiveAllActivityGift
error (2	.lq.Error"
rewards (2.lq.ExecuteRewardB
receive_gift (2,.lq.ResReceiveAllActivityGift.ReceiveRewardsU
ReceiveRewards

id (
from_account_id (
item_id (
count ("¶
ResUpgradeChallenge
error (2	.lq.Error'
task_progress (2.lq.TaskProgress
refresh_count (
level (
match_count (
	ticket_id ("¶
ResRefreshChallenge
error (2	.lq.Error'
task_progress (2.lq.TaskProgress
refresh_count (
level (
match_count (
	ticket_id ("¡
ResFetchChallengeInfo
error (2	.lq.Error'
task_progress (2.lq.TaskProgress
refresh_count (
level (
match_count (
	ticket_id (
rewarded_season ("0
ReqForceCompleteChallengeTask
task_id ("ˇ
ResFetchABMatch
error (2	.lq.Error
match_id (
match_count (
buy_in_count (
point (
rewarded (7
match_max_point (2.lq.ResFetchABMatch.MatchPoint
quit (-

MatchPoint
match_id (
point ("H
ReqStartUnifiedMatch
	match_sid (	
client_version_string (	"*
ReqCancelUnifiedMatch
	match_sid (	"‘
ResChallengeSeasonInfo
error (2	.lq.ErrorG
challenge_season_list (2(.lq.ResChallengeSeasonInfo.ChallengeInfoW
ChallengeInfo
	season_id (

start_time (
end_time (
state ("2
ReqReceiveChallengeRankReward
	season_id ("¢
ResReceiveChallengeRankReward
error (2	.lq.Error9
rewards (2(.lq.ResReceiveChallengeRankReward.Reward,
Reward
resource_id (
count ("#
ReqBuyInABMatch
match_id ("'
ReqGamePointRank
activity_id ("õ
ResGamePointRank
error (2	.lq.Error+
rank (2.lq.ResGamePointRank.RankInfo
	self_rank (-
RankInfo

account_id (
point ("H
ResFetchSelfGamePointRank
error (2	.lq.Error
	self_rate ("

ReqReadSNS

id ("H

ResReadSNS
error (2	.lq.Error 
sns_content (2.lq.SNSBlog"
ReqReplySNS

id ("H
ResReplySNS
error (2	.lq.Error
	sns_reply (2.lq.SNSReply"

ReqLikeSNS

id ("8

ResLikeSNS
error (2	.lq.Error
is_liked (";

ReqDigMine
activity_id (
point (2	.lq.Point"c

ResDigMine
error (2	.lq.Error
map (2.lq.MineReward
reward (2.lq.RewardSlot"#
ReqFetchLastPrivacy
type ("ì
ResFetchLastPrivacy
error (2	.lq.Error4
privacy (2#.lq.ResFetchLastPrivacy.PrivacyInfo,
PrivacyInfo
type (
version (	"Å
ReqCheckPrivacy
device_type (	.
versions (2.lq.ReqCheckPrivacy.Versions)
Versions
version (	
type ("/
ReqFetchRPGBattleHistory
activity_id ("Œ
ResFetchRPGBattleHistory
error (2	.lq.Error@
battle_result (2).lq.ResFetchRPGBattleHistory.BattleResult!
start_state (2.lq.RPGState#
current_state (2.lq.RPGStateç
BattleResult
uuid (	
chang (

ju (
ben (
target (
damage (
heal (
monster_seq (
	chain_atk (
killed	 (
is_luk
 (
is_dex (
is_extra (
reward (	
points (
is_zimo ("√
ResFetchRPGBattleHistoryV2
error (2	.lq.ErrorD
battle_result (2-.lq.ResFetchRPGBattleHistoryV2.BattleResultV2!
start_state (2.lq.RPGState#
current_state (2.lq.RPGStateK
recent_battle_result (2-.lq.ResFetchRPGBattleHistoryV2.BattleResultV2Ø
BattleResultV2
uuid (	
chang (

ju (
ben (
damage (
monster_seq (
killed	 ("
buff
 (2.lq.ActivityBuffData
points ("(
ReqBuyArenaTicket
activity_id ("%
ReqArenaReward
activity_id ("$
ReqEnterArena
activity_id ("Å
ResArenaReward
error (2	.lq.Error,
items (2.lq.ResArenaReward.RewardItem'

RewardItem

id (
count ("+
ReqReceiveRPGRewards
activity_id ("?
ReqReceiveRPGReward
activity_id (
monster_seq ("ç
ResReceiveRPGRewards
error (2	.lq.Error2
items (2#.lq.ResReceiveRPGRewards.RewardItem'

RewardItem

id (
count ("
ReqFetchOBToken
uuid (	"r
ResFetchOBToken
error (2	.lq.Error
token (	
create_time (
delay (

start_time ("A
ReqReceiveCharacterRewards
character_id (
level ("ô
ResReceiveCharacterRewards
error (2	.lq.Error8
items (2).lq.ResReceiveCharacterRewards.RewardItem'

RewardItem

id (
count ("9
ReqFeedActivityFeed
activity_id (
count ("ü
ResFeedActivityFeed
error (2	.lq.Error1
items (2".lq.ResFeedActivityFeed.RewardItem

feed_count ('

RewardItem

id (
count ("V
ReqSendActivityGiftToFriend
activity_id (
item_id (
	target_id ("P
ResSendActivityGiftToFriend
error (2	.lq.Error
send_gift_count ("9
ReqReceiveActivityGift
activity_id (

id ("K
ReqFetchFriendGiftActivityData
activity_id (
account_list ("ü
ResFetchFriendGiftActivityData
error (2	.lq.Error;
list (2-.lq.ResFetchFriendGiftActivityData.FriendData,
ItemCountData
item (
count (x

FriendData

account_id (?
items (20.lq.ResFetchFriendGiftActivityData.ItemCountData
receive_count ("7
ReqOpenPreChestItem
item_id (
pool_id ("P
ResOpenPreChestItem
error (2	.lq.Error
results (2.lq.OpenResult"+
ReqFetchVoteActivity
activity_id ("•
ResFetchVoteActivity
error (2	.lq.Error
update_time (3
data (2%.lq.ResFetchVoteActivity.VoteRankData)
VoteRankData

id (
share ("C
ReqVoteActivity
vote (
activity_id (
count ("O
ResVoteActivity
error (2	.lq.Error"
vote_records (2.lq.VoteData"*
ReqUnlockActivitySpot
	unique_id ("C
ReqUnlockActivitySpotEnding
	unique_id (
	ending_id ("1
ReqReceiveActivitySpotReward
	unique_id ("ù
ResReceiveActivitySpotReward
error (2	.lq.Error:
items (2+.lq.ResReceiveActivitySpotReward.RewardItem'

RewardItem

id (
count ("/
ReqLogReport
success (
failed (",
ReqBindOauth2
type (
token (	"
ReqFetchOauth2
type (":
ResFetchOauth2
error (2	.lq.Error
openid (	"A
ResDeleteAccount
error (2	.lq.Error
delete_time ("$
ReqSetLoadingImage
images ("õ
ResFetchShopInterval
error (2	.lq.Error5
result (2%.lq.ResFetchShopInterval.ShopInterval2
ShopInterval
group_id (
interval ("Æ
ResFetchActivityInterval
error (2	.lq.Error=
result (2-.lq.ResFetchActivityInterval.ActivityInterval9
ActivityInterval
activity_id (
interval ("F
ResFetchrecentFriend
error (2	.lq.Error
account_list ("2
ReqOpenGacha
activity_id (
count ("®
ResOpenGacha
error (2	.lq.Error
result_list ('
reward_items (2.lq.ExecuteReward*
sp_reward_items (2.lq.ExecuteReward
remain_count (" 
ReqTaskRequest
params ("?
ReqSimulationActivityTrain
activity_id (
type ("`
ResSimulationActivityTrain
error (2	.lq.Error
result_type (
final_stats ("F
ReqFetchSimulationGameRecord
	game_uuid (	
activity_id ("s
ResFetchSimulationGameRecord
error (2	.lq.Error9
messages (2'.lq.ActivitySimulationGameRecordMessage"5
ReqStartSimulationActivityGame
activity_id ("m
ResStartSimulationActivityGame
error (2	.lq.Error1
records (2 .lq.ActivitySimulationGameRecord">
ReqFetchSimulationGameRank
activity_id (
day ("õ
ResFetchSimulationGameRank
error (2	.lq.Error5
rank (2'.lq.ResFetchSimulationGameRank.RankInfo,
RankInfo
	character (
score ("@
ReqGenerateCombiningCraft
activity_id (
bin_id ("T
ResGenerateCombiningCraft
error (2	.lq.Error
pos (
craft_id ("F
ReqMoveCombiningCraft
activity_id (
from (

to ("¬
ResMoveCombiningCraft
error (2	.lq.Error
pos (
combined (
craft_id (2
bonus (2#.lq.ResMoveCombiningCraft.BonusData*
	BonusData
craft_id (
pos ("<
ReqCombiningRecycleCraft
activity_id (
pos ("]
ResCombiningRecycleCraft
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"1
ReqRecoverCombiningRecycle
activity_id ("U
ResRecoverCombiningRecycle
error (2	.lq.Error
craft_id (
pos ("T
ReqFinishCombiningOrder
activity_id (
	craft_pos (
	order_pos ("\
ResFinishCombiningOrder
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"Û
ResFetchInfo
error (2	.lq.Error&
server_time (2.lq.ResServerTime-
server_setting (2.lq.ResServerSettings(
client_value (2.lq.ResClientValue&
friend_list (2.lq.ResFriendList1
friend_apply_list (2.lq.ResFriendApplyList/
recent_friend (2.lq.ResFetchrecentFriend"
	mail_info (2.lq.ResMailInfo0
receive_coin_info	 (2.lq.ResReviveCoinInfo$

title_list
 (2.lq.ResTitleList 
bag_info (2.lq.ResBagInfo"
	shop_info (2.lq.ResShopInfo/
shop_interval (2.lq.ResFetchShopInterval1
activity_data (2.lq.ResAccountActivityData7
activity_interval (2.lq.ResFetchActivityInterval*
activity_buff (2.lq.ResActivityBuff$

vip_reward (2.lq.ResVipReward1
month_ticket_info (2.lq.ResMonthTicketInfo'
achievement (2.lq.ResAchievement.
comment_setting (2.lq.ResCommentSetting0
account_settings (2.lq.ResAccountSettings1
mod_nickname_time (2.lq.ResModNicknameTime
misc (2.lq.ResMisc)
announcement (2.lq.ResAnnouncement*
activity_list (2.lq.ResActivityList,
character_info (2.lq.ResCharacterInfo/
all_common_views (2.lq.ResAllcommonViewsB
collected_game_record_list (2.lq.ResCollectedGameRecordList3
maintain_notice (2.lq.ResFetchMaintainNotice0
random_character (2.lq.ResRandomCharacter;
maintenance_info  (2!.lq.ResFetchServerMaintenanceInfo'
	seer_info! (2.lq.ResFetchSeerInfo8
annual_report_info" (2.lq.ResFetchAnnualReportInfo"k
ResFetchSeerInfo
error (2	.lq.Error
remain_count (

date_limit (
expire_time ("ª
ResFetchServerMaintenanceInfo]
function_maintenance (2?.lq.ResFetchServerMaintenanceInfo.ServerFunctionMaintenanceInfo;
ServerFunctionMaintenanceInfo
name (	
open ("E
ReqUpgradeVillageBuilding
building_id (
activity_id ("l
ReqReceiveVillageBuildingReward
activity_id (
building_id (
rewards (2.lq.RewardSlot"d
ResReceiveVillageBuildingReward
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"8
ReqStartVillageTrip
dest (
activity_id ("d
ReqReceiveVillageTripReward
activity_id (
dest_id (
rewards (2.lq.RewardSlot"`
ResReceiveVillageTripReward
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward">
ReqCompleteVillageTask
task_id (
activity_id ("[
ResCompleteVillageTask
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"D
ReqGetFriendVillageData
account_list (
activity_id ("®
ResGetFriendVillageData
error (2	.lq.Error;
list (2-.lq.ResGetFriendVillageData.FriendVillageData6
FriendVillageData

account_id (
level ("S
ReqSetVillageWorker
building_id (

worker_pos (
activity_id ("o
ResSetVillageWorker
error (2	.lq.Error)
building (2.lq.VillageBuildingData
update_time ("*
ReqNextRoundVillage
activity_id ("_
ResNextRoundVillage
error (2	.lq.Error.
activity_data (2.lq.ActivityVillageData"U
"ReqResolveFestivalActivityProposal
activity_id (

id (
select ("ù
"ResResolveFestivalActivityProposal
error (2	.lq.Error
effected_buff (
result ('
reward_items (2.lq.ExecuteResult
level ("R
ReqResolveFestivalActivityEvent
activity_id (

id (
select ("ù
ResResolveFestivalActivityEvent
error (2	.lq.Error
effected_buff ('
reward_items (2.lq.ExecuteResult
	ending_id (
level ("-
ReqBuyFestivalProposal
activity_id ("b
ResBuyFestivalProposal
error (2	.lq.Error.
new_proposal (2.lq.FestivalProposalData"=
ReqIslandActivityMove
activity_id (
zone_id ("∑
ReqIslandActivityBuy
activity_id (0
items (2!.lq.ReqIslandActivityBuy.BuyItemsX
BuyItems
goods_id (
pos (
rotate (
bag_id (
price ("ñ
ReqIslandActivitySell
activity_id (1
items (2".lq.ReqIslandActivitySell.SellItem5
SellItem
bag_id (

id (
price ("Ö
ReqIslandActivityTidyBag
activity_id (6
bag_data (2$.lq.ReqIslandActivityTidyBag.BagDataõ
BagData
bag_id (<
items (2-.lq.ReqIslandActivityTidyBag.BagData.ITemData
drops (3
ITemData

id (
pos (
rotate ("R
ReqIslandActivityUnlockBagGrid
activity_id (
bag_id (
pos ("ù
ContestSetting2
level_limit (2.lq.ContestSetting.LevelLimit

game_limit (
system_broadcast ()

LevelLimit
type (
value ("Û
ReqCreateCustomizedContest
name (	
	open_show ('
game_rule_setting (2.lq.GameMode

start_time (
end_time (

auto_match (
	rank_rule (+
contest_setting (2.lq.ContestSetting
	rank_type	 ("I
ResCreateCustomizedContest
error (2	.lq.Error
	unique_id ("4
$ReqFetchmanagerCustomizedContestList
lang (	"m
$ResFetchManagerCustomizedContestList
error (2	.lq.Error+
contests (2.lq.CustomizedContestBase"5
 ReqFetchManagerCustomizedContest
	unique_id ("ø
 ResFetchManagerCustomizedContest
error (2	.lq.Error
name (	
	open_show ('
game_rule_setting (2.lq.GameMode

start_time (
end_time (

auto_match (
	rank_rule (
check_state	 (
checking_name
 (	+
contest_setting (2.lq.ContestSetting
	rank_type ("˙
!ReqUpdateManagerCustomizedContest
name (	
	open_show ('
game_rule_setting (2.lq.GameMode

start_time (
end_time (
	unique_id (

auto_match (
	rank_rule (+
contest_setting	 (2.lq.ContestSetting"M
ReqFetchContestPlayerRank
	unique_id (
limit (
offset ("ö
ResFetchContestPlayerRank
error (2	.lq.Error
total (6
rank (2(.lq.ResFetchContestPlayerRank.SeasonRank=
player_data (2(.lq.ResFetchContestPlayerRank.PlayerDataŸ
ContestPlayerAccountData
total_game_count (^
recent_games (2H.lq.ResFetchContestPlayerRank.ContestPlayerAccountData.ContestGameResultm
highest_series_points (2N.lq.ResFetchContestPlayerRank.ContestPlayerAccountData.ContestSeriesGameResult
accumulate_point (6
ContestGameResult
rank (
total_point (Å
ContestSeriesGameResult
key (Y
results (2H.lq.ResFetchContestPlayerRank.ContestPlayerAccountData.ContestGameResultã

SeasonRank

account_id (
nickname (	D
data (26.lq.ResFetchContestPlayerRank.ContestPlayerAccountData
	team_name (	s

PlayerData
rank (D
data (26.lq.ResFetchContestPlayerRank.ContestPlayerAccountData
	team_name (	"K
ReqFetchContestTeamRank
	unique_id (
limit (
offset ("í
ResFetchContestTeamRank
error (2	.lq.Error
total (8
rank (2*.lq.ResFetchContestTeamRank.SeasonTeamRankB
self_team_rank (2*.lq.ResFetchContestTeamRank.SeasonTeamRankV
ContestTeamData
total_point (
total_game_count (
member_count (x
SeasonTeamRank
team_id (
name (	9
data (2+.lq.ResFetchContestTeamRank.ContestTeamData
rank ("Q
ReqFetchContestTeamPlayerRank
	unique_id (
offset (
limit ("^
ReqFetchContestTeamMember
	unique_id (
team_id (
offset (
limit ("ı
ResFetchContestTeamMember
error (2	.lq.Error
total (A
rank (23.lq.ResFetchContestTeamMember.ContestTeamMemberRankl
ContestTeamMemberRank

account_id (
total_game_count (
total_score (
nickname (	",
ReqFetchReadyPlayerList
	unique_id ("®
ResFetchReadyPlayerList
error (2	.lq.Error0
list (2".lq.ResFetchReadyPlayerList.PlayerA
Player

account_id (
nickname (	
	team_name (	"~
ReqCreateGamePlan
	unique_id (
account_list (
game_start_time (
shuffle_seats (
ai_level ("L
"ResGenerateContestManagerLoginCode
error (2	.lq.Error
code (	"1
ReqAmuletActivityFetchInfo
activity_id ("\
ResAmuletActivityFetchInfo
error (2	.lq.Error$
data (2.lq.ActivityAmuletData"2
ReqAmuletActivityFetchBrief
activity_id ("î
ResAmuletActivityFetchBrief
error (2	.lq.Error.
upgrade (2.lq.ActivityAmuletUpgradeData?
illustrated_book (2%.lq.ActivityAmuletIllustratedBookData6
game_records (2 .lq.ActivityAmuletGameRecordData2
	statistic (2.lq.ActivityAmuletStatisticData"1
ReqFetchAmuletActivityData
activity_id ("\
ResFetchAmuletActivityData
error (2	.lq.Error$
data (2.lq.ActivityAmuletData"W
ResAmuletEventResponse
error (2	.lq.Error#
events (2.lq.AmuletEventData"1
ReqAmuletActivityStartGame
activity_id ("P
ReqAmuletActivityOperate
activity_id (
type (
	tile_list ("/
ReqAmuletActivityUpgrade
activity_id (">
ReqAmuletActivitySelectPack
activity_id (

id ("7
ReqAmuletActivityBuy
activity_id (

id (">
ReqAmuletActivitySellEffect
activity_id (

id ("E
ReqAmuletActivityEffectSort
activity_id (
	sorted_id (".
ReqAmuletActivityGiveup
activity_id ("3
ReqAmuletActivityRefreshShop
activity_id ("M
!ReqAmuletActivitySelectFreeEffect
activity_id (
selected_id ("C
 ReqAmuletActivityUpgradeShopBuff
activity_id (

id ("3
ReqAmuletActivityEndShopping
activity_id ("Y
ReqAmuletActivitySetSkillLevel
activity_id ("
skill (2.lq.AmuletSkillData"G
ResAmuletActivityMaintainInfo
error (2	.lq.Error
mode (	"D
!ReqAmuletActivitySelectRewardPack
activity_id (

id ("K
!ReqAmuletActivitySelectBookEffect
activity_id (
	effect_id ("?
ReqStoryActivityUnlock
activity_id (
story_id ("X
ReqStoryActivityUnlockEnding
activity_id (
story_id (
	ending_id ("_
#ReqStoryActivityReceiveEndingReward
activity_id (
story_id (
	ending_id ("S
ResStoryReward
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"L
#ReqStoryActivityReceiveFinishReward
activity_id (
story_id ("O
&ReqStoryActivityReceiveAllFinishReward
activity_id (
story_id ("b
&ReqStoryActivityUnlockEndingAndReceive
activity_id (
story_id (
	ending_id ("ƒ
&ResStoryActivityUnlockEndingAndReceive
error (2	.lq.Error(
ending_reward (2.lq.ExecuteReward(
finish_reward (2.lq.ExecuteReward,
all_finish_reward (2.lq.ExecuteReward"A
ReqFetchActivityRank
activity_id (
account_list ("ˆ
ResFetchActivityRank
error (2	.lq.Error8
items (2).lq.ResFetchActivityRank.ActivityRankItem7
self (2).lq.ResFetchActivityRank.ActivityRankItemQ
ActivityRankItem

account_id (
score (
data (	
rank (":
ReqFetchQuestionnaireList
lang (	
channel (	"r
ResFetchQuestionnaireList
error (2	.lq.Error$
list (2.lq.QuestionnaireBrief
finished_list ("H
ReqFetchQuestionnaireDetail

id (
lang (	
channel (	"`
ResFetchQuestionnaireDetail
error (2	.lq.Error'
detail (2.lq.QuestionnaireDetail"/
ReqSetVerifiedHidden
verified_hidden ("î
ReqSubmitQuestionnaire
questionnaire_id ( 
questionnaire_version_id (?
answers (2..lq.ReqSubmitQuestionnaire.QuestionnaireAnswer
	open_time (
finish_time (
client (	ƒ
QuestionnaireAnswer
question_id (W
values (2G.lq.ReqSubmitQuestionnaire.QuestionnaireAnswer.QuestionnaireAnswerValue?
QuestionnaireAnswerValue
value (	
custom_input (	"<
ReqSetFriendRoomRandomBotChar
disable_random_char ("L
ReqFetchAccountGameHuRecords
uuid (	
category (
type ("Ç
ResFetchAccountGameHuRecords
error (2	.lq.Error?
records (2..lq.ResFetchAccountGameHuRecords.GameHuRecordsÜ
GameHuRecords
chang (

ju (
ben (
title_id (
hands (	
ming (	
hupai (	
hu_fans ("N
ReqFetchAccountInfoExtra

account_id (
category (
type ("ª
ResFetchAccountInfoExtra
error (2	.lq.ErrorH
recent_games (22.lq.ResFetchAccountInfoExtra.AccountInfoGameRecordF
hu_type_details (2-.lq.ResFetchAccountInfoExtra.GameHuTypeDetailM
game_rank_details (22.lq.ResFetchAccountInfoExtra.AccountGameRankDetailº
AccountInfoGameRecord
uuid (	

start_time (
end_time (
tag (
sub_tag (
rank (
final_point (U
results (2D.lq.ResFetchAccountInfoExtra.AccountInfoGameRecord.AccountGameResult÷
AccountGameResult
rank (

account_id (
nickname (	
verified (
grading_score (
final_point (
seat (
level (2.lq.AccountLevel 
level3	 (2.lq.AccountLevel/
GameHuTypeDetail
type (
count (4
AccountGameRankDetail
rank (
count ("}
ReqSetAccountFavoriteHu
mode (
category (
type (
uuid (	
chang (

ju (
ben (""
ReqFetchSeerReport
uuid (	"N
ResFetchSeerReport
error (2	.lq.Error
report (2.lq.SeerReport"#
ReqCreateSeerReport
uuid (	"S
ResCreateSeerReport
error (2	.lq.Error"
seer_report (2.lq.SeerBrief"[
ResFetchSeerReportList
error (2	.lq.Error'
seer_report_list (2.lq.SeerBrief"R
ReqSelectChestChooseUp
activity_id (
	selection (
chest_id (",
ReqGenerateAnnualReportToken
lang (	"T
ResGenerateAnnualReportToken
error (2	.lq.Error
token (	
url (	"Z
ResFetchAnnualReportInfo
error (2	.lq.Error

start_time (
end_time ("5
ReqRemarkFriend

account_id (
remark (	"0
ReqSimV2ActivityFetchInfo
activity_id ("Y
ResSimV2ActivityFetchInfo
error (2	.lq.Error"
data (2.lq.SimulationV2Data"2
ReqSimV2ActivityStartSeason
activity_id ("c
ResSimV2ActivityStartSeason
error (2	.lq.Error*
season (2.lq.SimulationV2SeasonData"K
ReqSimV2ActivityTrain
activity_id (
ability (
skip ("ã
ResSimV2ActivityTrain
error (2	.lq.Error$
event (2.lq.SimulationV2Event(
ability (2.lq.SimulationV2Ability
round (+
effect_list (2.lq.SimulationV2Effect
train_result (
is_end (&
record (2.lq.SimulationV2Record"H
ReqSimV2ActivitySelectEvent
activity_id (
selection_id ("–
ResSimV2ActivitySelectEvent
error (2	.lq.Error$
event (2.lq.SimulationV2Event(
ability (2.lq.SimulationV2Ability$
match (2.lq.SimulationV2Match+
effect_list (2.lq.SimulationV2Effect
round (
is_end (
	result_id	 (&
record
 (2.lq.SimulationV2Record
effected_buff_list ("1
ReqSimV2ActivityStartMatch
activity_id ("≈
ResSimV2ActivityStartMatch
error (2	.lq.Error$
event (2.lq.SimulationV2Event$
match (2.lq.SimulationV2Match+
effect_list (2.lq.SimulationV2Effect
is_match_end ("/
ReqSimV2ActivityEndMatch
activity_id ("õ
ResSimV2ActivityEndMatch
error (2	.lq.Error
round (
is_end (&
record (2.lq.SimulationV2Record
total_score (2
match_history (2.lq.SimulationV2MatchRecordE
rewards (24.lq.ResSimV2ActivityEndMatch.SimulationV2MatchReward+
effect_list (2.lq.SimulationV2Effect(
ability	 (2.lq.SimulationV2Ability7
SimulationV2MatchReward
type (
params ("-
ReqSimV2ActivityGiveUp
activity_id ("[
ReqSimV2ActivitySetUpgrade
activity_id ((
upgrade (2.lq.SimulationV2Ability"K
 ReqProgressRewardActivityReceive
activity_id (

progresses ("e
 ResProgressRewardActivityReceive
error (2	.lq.Error'
reward_items (2.lq.ExecuteReward"9
"ReqFetchProgressRewardActivityInfo
activity_id ("P
"ResFetchProgressRewardActivityInfo
error (2	.lq.Error
progress ("]
ReqShootActivityAttackEnemies
activity_id (
bullets_count (
position ("›
ResShootActivityAttackEnemies
error (2	.lq.ErrorL
records (2;.lq.ResShootActivityAttackEnemies.ActivityShootAttackRecord2
value_change (2.lq.ActivityShootValueChangeü
ActivityShootAttackRecord
position ()
enemy (2.lq.ActivityShootEnemyInfo
level (

reward_ids ("
rewards (2.lq.ExecuteReward"I
AmuletBadgeData

id (
uid (
store (	
random ("|
AmuletEffectData

id (
uid (
store (	"
badge (2.lq.AmuletBadgeData
volume (
tags ("&

AmuletTile

id (
tile (	"+
AmuletBuffData

id (
store (	"P
AmuletGameShopGoods

id (
sold (
goods_id (
price ("F
AmuletActivityTingInfo
tile (	
fan (	
	ting_tile (	"4
AmuletShowDesktopTileData

id (
pos ("1
AmuletMingInfo
type (
	tile_list ("
AmuletGameOperation
type (/
gang (2!.lq.AmuletGameOperation.GangTiles
value (
	GangTiles
tiles (".
AmuletTileScore
tile (	
score (	"ä
ActivityAmuletHuRecord
point (	
pai (	
fan (	
base (	9
effect_builds (2".lq.ActivityAmuletEffectRecordData"^
AmuletEffectCounterData
	effect_id (
pack_candidate_count (

gain_count ("Ì
AmuletGameRecordData
yiman_count (
level_hu_count (
game_hu_count (
effect_gain (
coin_consume (	
	coin_gain (	.

highest_hu (2.lq.ActivityAmuletHuRecord
highest_level_score (	
highest_fan	 (	

pack_count
 (
round_count (3
effect_counter (2.lq.AmuletEffectCounterData
hu_tiles_id (",
AmuletSkillData

id (
level ("?
ActivityAmuletUpgradeData"
skill (2.lq.AmuletSkillData"‡
AmuletGameRoundData
pool (2.lq.AmuletTile$
tile_replace (2.lq.AmuletTile
	tian_dora (	
dora (
hands (
used_desktop ( 
ming	 (2.lq.AmuletMingInfo
locked_tile (
change_tile_count (
total_change_tile_count (/
next_operation (2.lq.AmuletGameOperation-
	ting_list (2.lq.AmuletActivityTingInfo
point (	
target_point (	
locked_tile_count (
mountain (
used (
desktop
 (
show_desktop (

after_gang (
desktop_remain (9
show_desktop_tiles (2.lq.AmuletShowDesktopTileData"5
AmuletEffectCandidate

id (
badge_id ("í
AmuletGameEffectData)
effect_list (2.lq.AmuletEffectData%
	buff_list (2.lq.AmuletBuffData+
skill_buff_list (2.lq.AmuletBuffData*
shop_buff_list (2.lq.AmuletBuffData9
free_reward_candidates (2.lq.AmuletEffectCandidate:
level_reward_candidates (2.lq.AmuletEffectCandidate
level_reward_packs (!
current_level_reward_pack (
max_effect_volume	 ("•
AmuletShopData&
goods (2.lq.AmuletGameShopGoods8
candidate_effect_list (2.lq.AmuletEffectCandidate
shop_refresh_count (
refresh_price ("Ú
AmuletGameData&
round (2.lq.AmuletGameRoundData(
effect (2.lq.AmuletGameEffectData$
game (2.lq.AmuletGameInfoData
stage ( 
shop (2.lq.AmuletShopData(
record (2.lq.AmuletGameRecordData
ended ("º
AmuletGameInfoData
level (
coin (	
max_effect_volume (
next_boss_buff (
	boss_buff (+
tile_score_map (2.lq.AmuletTileScore
book_effect_id ("X
!ActivityAmuletIllustratedBookData
effect_collection (
badge_collection ("N
ActivityAmuletEffectRecordData

id (
badge_id (
volume ("ö
ActivityAmuletGameRecordData9
effect_builds (2".lq.ActivityAmuletEffectRecordData
level (
highest_level_score (	
highest_fan (	
highest_score (	
coin_consumed (	

pack_count (
time (.

highest_hu	 (2.lq.ActivityAmuletHuRecord"ì
ActivityAmuletStatisticData
highest_level (.

highest_hu (2.lq.ActivityAmuletHuRecord
highest_level_score (	
highest_fan (	
highest_score (	
pass_game_count (
round_count (
open_pack_count (
highest_coin_consumed	 (	"—
ActivityAmuletData
activity_id ( 
game (2.lq.AmuletGameData
version (.
upgrade (2.lq.ActivityAmuletUpgradeData?
illustrated_book (2%.lq.ActivityAmuletIllustratedBookData
book_effect_id (6
game_records (2 .lq.ActivityAmuletGameRecordData2
	statistic (2.lq.ActivityAmuletStatisticData"B
	AmuletFan

id (
val (	
count (
yiman ("‡
AmuletHookResult8

add_effect (2$.lq.AmuletHookResult.AddEffectResult
remove_effect (
add_buff (
remove_buff (
add_tian_dora (	4
add_dora (2".lq.AmuletHookResult.AddDoraResult5
coin_modify (2 .lq.AmuletHookResult.ValueResult$
tile_replace
 (2.lq.AmuletTile
add_show_tile (.
modify_tile_score (2.lq.AmuletTileScore
modify_desktop_count (!
modify_show_desktop_count (
modify_lock_tile_count (!
modify_change_hands_count (&
modify_change_hands_tile_count (
force_moqie (

replace_hu (
modify_target_point (	
upgrade_level (:
modify_dora (2%.lq.AmuletHookResult.ModifyDoraResult
modify_dora_max_count (
modify_shop_goods_count (
modify_shop_rare_weight (
modify_shop_goods_price (
modify_shop_pack_effect (
modify_effect_max_count (-
modify_goods (2.lq.AmuletGameShopGoods
remove_goods  (5
modify_base! (2 .lq.AmuletHookResult.ValueResult4

modify_fan" (2 .lq.AmuletHookResult.ValueResult&
modify_fan_info% (2.lq.AmuletFan>
transform_effect' (2$.lq.AmuletHookResult.TransformResult0
	add_badge( (2.lq.AmuletHookResult.AddBadge
remove_badge) (
modify_effect_price* (	4
copy_effect+ (2.lq.AmuletHookResult.CopyEffect
effect_growth, (
modify_tile_score_aura- (	
modify_hule_count. (
can_gang/ ( 
modify_change_hands_list0 (M
modify_change_desktop1 (2..lq.AmuletHookResult.AmuletChangeDesktopResult
self_effect_id2 (
modify_change_coin3 (	+
set_tile_score4 (2.lq.AmuletTileScore@
upgrade_effect5 (2(.lq.AmuletHookResult.UpgradeEffectResult3
modify_tile_base_score6 (2.lq.AmuletTileScore≠
AddEffectResult
uid (

id (

merge_type (
merged_list (
merged_result ("
badge (2.lq.AmuletBadgeData
store (	
volume (,
AddDoraResult
count (
list (<
ValueResult
origin (	
modify (	
final (	p
ModifyDoraResult
tile (	
is_dora (
is_red_dora (
is_tian_dora (

dora_count (k
TransformResult
uid (
	effect_id (8

add_result (2$.lq.AmuletHookResult.AddEffectResult<
AddBadge
uid (
badge_id (
	badge_uid (+

CopyEffect
uid (
from_uid (û
AmuletChangeDesktopResult9
show_desktop_tiles (2.lq.AmuletShowDesktopTileData
locked_tile_count (
desktop_remain (
locked_tile (q
UpgradeEffectResult
uid (

id ("
badge (2.lq.AmuletBadgeData
store (	
volume ("e
AmuletEffectedHookData
uid (

id ($
result (2.lq.AmuletHookResult
type ("[
 AmuletEffectCandidatesArrayDirty
dirty ((
value (2.lq.AmuletEffectCandidate"D
AmuletTileArrayDirty
dirty (
value (2.lq.AmuletTile"+
StringDirty
dirty (
value (	"0
StringArrayDirty
dirty (
value (	"0
UInt32ArrayDirty
dirty (
value ("L
AmuletMingInfoArrayDirty
dirty (!
value (2.lq.AmuletMingInfo"+
UInt32Dirty
dirty (
value ("V
AmuletGameOperationArrayDirty
dirty (&
value (2.lq.AmuletGameOperation"T
AmuletTingInfoArrayDirty
dirty ()
value (2.lq.AmuletActivityTingInfo"b
#AmuletShowDesktopTileDataArrayDirty
dirty (,
value (2.lq.AmuletShowDesktopTileData"¥
AmuletRoundDataChanges&
pool (2.lq.AmuletTileArrayDirty.
tile_replace (2.lq.AmuletTileArrayDirty'
	tian_dora (2.lq.StringArrayDirty"
dora (2.lq.UInt32ArrayDirty#
hands (2.lq.UInt32ArrayDirty*
used_desktop (2.lq.UInt32ArrayDirty"
used (2.lq.UInt32ArrayDirty*
ming	 (2.lq.AmuletMingInfoArrayDirty)
locked_tile (2.lq.UInt32ArrayDirty*
change_tile_count (2.lq.UInt32Dirty0
total_change_tile_count (2.lq.UInt32Dirty9
next_operation (2!.lq.AmuletGameOperationArrayDirty/
	ting_list (2.lq.AmuletTingInfoArrayDirty
point (2.lq.StringDirty%
target_point (2.lq.StringDirty'
desktop_remain (2.lq.UInt32DirtyC
show_desktop_tiles (2'.lq.AmuletShowDesktopTileDataArrayDirty*
locked_tile_count (2.lq.UInt32Dirty"P
AmuletEffectDataArrayDirty
dirty (#
value (2.lq.AmuletEffectData"L
AmuletBuffDataArrayDirty
dirty (!
value (2.lq.AmuletBuffData"≠
AmuletEffectDataChanges3
effect_list (2.lq.AmuletEffectDataArrayDirty/
	buff_list (2.lq.AmuletBuffDataArrayDirty5
skill_buff_list (2.lq.AmuletBuffDataArrayDirty4
shop_buff_list (2.lq.AmuletBuffDataArrayDirtyD
free_reward_candidates (2$.lq.AmuletEffectCandidatesArrayDirtyE
level_reward_candidates (2$.lq.AmuletEffectCandidatesArrayDirty2
current_level_reward_pack (2.lq.UInt32Dirty"N
AmuletTileScoreArrayDirty
dirty ("
value (2.lq.AmuletTileScore"î
AmuletGameInfoDataChanges
level (2.lq.UInt32Dirty
coin (2.lq.StringDirty*
max_effect_volume (2.lq.UInt32Dirty,
next_boss_buff (2.lq.UInt32ArrayDirty'
	boss_buff (2.lq.UInt32ArrayDirty5
tile_score_map (2.lq.AmuletTileScoreArrayDirty"R
AmuletShopGoodsArrayDirty
dirty (&
value (2.lq.AmuletGameShopGoods"ﬂ
AmuletShopDataChanges,
goods (2.lq.AmuletShopGoodsArrayDirtyC
candidate_effect_list (2$.lq.AmuletEffectCandidatesArrayDirty+
shop_refresh_count (2.lq.UInt32Dirty&
refresh_price (2.lq.UInt32Dirty"W
ActivityAmuletHuRecordDirty
dirty ()
value (2.lq.ActivityAmuletHuRecord"^
!AmuletEffectCounterDataArrayDirty
dirty (*
value (2.lq.AmuletEffectCounterData"î
AmuletRecordDataChanges$
yiman_count (2.lq.UInt32Dirty'
level_hu_count (2.lq.UInt32Dirty&
game_hu_count (2.lq.UInt32Dirty$
effect_gain (2.lq.UInt32Dirty%
coin_consume (2.lq.StringDirty"
	coin_gain (2.lq.StringDirty3

highest_hu (2.lq.ActivityAmuletHuRecordDirty,
highest_level_score (2.lq.StringDirty$
highest_fan	 (2.lq.StringDirty#

pack_count
 (2.lq.UInt32Dirty$
round_count (2.lq.UInt32Dirty=
effect_counter (2%.lq.AmuletEffectCounterDataArrayDirty"ç
AmuletValueChanges)
round (2.lq.AmuletRoundDataChanges+
effect (2.lq.AmuletEffectDataChanges+
game (2.lq.AmuletGameInfoDataChanges
stage ('
shop (2.lq.AmuletShopDataChanges+
record (2.lq.AmuletRecordDataChanges
ended ("ê
AmuletEventResult5
deal_result (2 .lq.AmuletEventResult.DealResult1
	hu_result (2.lq.AmuletEventResult.HuResult<
game_end_result (2#.lq.AmuletEventResult.GameEndResult5
gang_result (2 .lq.AmuletEventResult.GangResult;
upgrade_result (2#.lq.AmuletEventResult.UpgradeResult+
new_game_result (2.lq.AmuletGameDataB
sell_effect_result (2&.lq.AmuletEventResult.SellEffectResultB
select_pack_result (2&.lq.AmuletEventResult.SelectPackResult

DealResult
tile (ﬁ
HuResult7
hu_final (2%.lq.AmuletEventResult.HuResult.HuInfo6
hu_base (2%.lq.AmuletEventResult.HuResult.HuInfoa
HuInfo
tile (
fan_list (2.lq.AmuletFan
fan (	
base (	
point (	
GameEndResult
reason (

GangResult
new_dora (7
UpgradeResult

level_coin (	

point_coin (	!
SellEffectResult
price (	è
SelectPackResult
uid (

id (

merge_type (
merged_list (
merged_result ("
badge (2.lq.AmuletBadgeData",
AmuletEventHookData
remove_effect ("◊
AmuletEventData
type (2
effected_hooks (2.lq.AmuletEffectedHookData-
value_changes (2.lq.AmuletValueChanges%
result (2.lq.AmuletEventResult,
event_hooks (2.lq.AmuletEventHookData"n
ReqAuthGame

account_id (
token (	
	game_uuid (	
session (	
gift (	

vs ("÷
ResAuthGame
error (2	.lq.Error#
players (2.lq.PlayerGameView
	seat_list (
is_game_start (#
game_config (2.lq.GameConfig
ready_id_list ("
robots (2.lq.PlayerGameView"∏
GameRestore"
snapshot (2.lq.GameSnapshot$
actions (2.lq.ActionPrototype
passed_waiting_time (

game_state (

start_time (
last_pause_time_ms ("m
ResEnterGame
error (2	.lq.Error
is_end (
step (%
game_restore (2.lq.GameRestore"-
ReqSyncGame
round_id (	
step ("l
ResSyncGame
error (2	.lq.Error
is_end (
step (%
game_restore (2.lq.GameRestore"»
ReqSelfOperation
type (
index (
tile (	
cancel_operation (
moqie (
timeuse (

tile_state (
change_tiles (	
tile_states	 (
gap_type
 ("X
ReqChiPengGang
type (
index (
cancel_operation (
timeuse (":
ReqBroadcastInGame
content (	
except_self (")
ReqGMCommandInGaming
	json_data (	"W
ResGamePlayerState
error (2	.lq.Error'

state_list (2.lq.GamePlayerState"
ReqVoteGameEnd
yes ("U
ResGameEndVote
success (
vote_cd_end_time (
error (2	.lq.Error"
ReqAuthObserve
token (	"V
ResStartObserve
head (2.lq.GameLiveHead#
passed (2.lq.GameLiveSegment"7
NotifyNewGame
	game_uuid (	
player_list (	"2
NotifyPlayerLoadGameReady
ready_id_list ("4
NotifyGameBroadcast
seat (
content (	"8
NotifyGameEndResult!
result (2.lq.GameEndResult"%
NotifyGameTerminate
reason (	"O
NotifyPlayerConnectionState
seat ("
state (2.lq.GamePlayerState"k
NotifyAccountLevelChange 
origin (2.lq.AccountLevel
final (2.lq.AccountLevel
type ("Æ
NotifyGameFinishReward
mode_id (<
level_change (2&.lq.NotifyGameFinishReward.LevelChange:
match_chest (2%.lq.NotifyGameFinishReward.MatchChest@
main_character (2(.lq.NotifyGameFinishReward.MainCharacter@
character_gift (2(.lq.NotifyGameFinishReward.CharacterGift(
badges (2.lq.BadgeAchieveProgress^
LevelChange 
origin (2.lq.AccountLevel
final (2.lq.AccountLevel
type (q

MatchChest
chest_id (
origin (
final (
	is_graded (
rewards (2.lq.RewardSlot8
MainCharacter
level (
exp (
add (N
CharacterGift
origin (
final (
add (
	is_graded ("†
NotifyActivityReward@
activity_reward (2'.lq.NotifyActivityReward.ActivityRewardF
ActivityReward
activity_id (
rewards (2.lq.RewardSlot"ä
NotifyActivityPoint>
activity_points (2%.lq.NotifyActivityPoint.ActivityPoint3
ActivityPoint
activity_id (
point ("ú
NotifyLeaderboardPointG
leaderboard_points (2+.lq.NotifyLeaderboardPoint.LeaderboardPoint9
LeaderboardPoint
leaderboard_id (
point ("!
NotifyGamePause
paused ("†
NotifyEndGameVote1
results (2 .lq.NotifyEndGameVote.VoteResult

start_time (
duration_time (-

VoteResult

account_id (
yes ("3
NotifyObserveData
unit (2.lq.GameLiveUnit"
ActionMJStart"A
NewRoundOpenedTiles
seat (
tiles (	
count ("F
MuyuInfo
seat (
count (
	count_max (

id ("ä
ChuanmaGang

old_scores (
delta_scores (
scores (
gameend (2.lq.GameEnd#
hules_history (2.lq.HuleInfo"u
YongchangInfo
seat (
moqie_count (
moqie_bonus (
shouqie_count (
shouqie_bonus ("$
ActionNewCard
field_spell ("$
RecordNewCard
field_spell ("Í
ActionNewRound
chang (

ju (
ben (
tiles (	
dora (	
scores (,
	operation (2.lq.OptionalOperationList
liqibang ()
	tingpais0	 (2.lq.TingPaiDiscardInfo"
	tingpais1
 (2.lq.TingPaiInfo

al (
md5 (	
left_tile_count (
doras (	&
opens (2.lq.NewRoundOpenedTiles
muyu (2.lq.MuyuInfo
ju_count (
field_spell (
sha256 (	$
	yongchang (2.lq.YongchangInfo

saltSha256 (	"¯
RecordNewRound
chang (

ju (
ben (
dora (	
scores (
liqibang (
tiles0 (	
tiles1 (	
tiles2	 (	
tiles3
 (	+
tingpai (2.lq.RecordNewRound.TingPai,
	operation (2.lq.OptionalOperationList
md5 (	
paishan (	
left_tile_count (
doras (	&
opens (2.lq.NewRoundOpenedTiles
muyu (2.lq.MuyuInfo-

operations (2.lq.OptionalOperationList
ju_count (
field_spell (
sha256 (	$
	yongchang (2.lq.YongchangInfo

saltSha256 (	
salt (	;
TingPai
seat ("
	tingpais1 (2.lq.TingPaiInfo"ô
GameSnapshot
chang (

ju (
ben (
index_player (
left_tile_count (
hands (	
doras (	
liqibang (0
players	 (2.lq.GameSnapshot.PlayerSnapshot
zhenting
 (Ω
PlayerSnapshot
score (
liqiposition (
tilenum (
qipais (	3
mings (2$.lq.GameSnapshot.PlayerSnapshot.Fulu0
Fulu
type (
tile (	
from (";
ActionPrototype
step (
name (	
data ("c
GameDetailRecords
records (
version (
actions (2.lq.GameAction
bar ("…
GameSelfOperation
type (
index (
tile (	
cancel_operation (
moqie (
timeuse (

tile_state (
change_tiles (	
tile_states	 (
gap_type
 ("Y
GameChiPengGang
type (
index (
cancel_operation (
timeuse ("
GameVoteGameEnd
yes ("ß
GameUserInput
seat (
type (
emo ((
	operation
 (2.lq.GameSelfOperation 
cpg (2.lq.GameChiPengGang!
vote (2.lq.GameVoteGameEnd"+
GameUserEvent
seat (
type ("ú

GameAction
passed (
type (
result (%

user_input (2.lq.GameUserInput%

user_event (2.lq.GameUserEvent

game_event ("z
OptionalOperation
type (
combination (	
change_tiles (	
change_tile_states (
gap_type ("z
OptionalOperationList
seat (-
operation_list (2.lq.OptionalOperation
time_add (

time_fixed ("n
LiQiSuccess
seat (
score (
liqibang (
failed ( 
liqi_type_beishuizhizhan ("0
FanInfo
name (	
val (

id ("„
HuleInfo
hand (	
ming (	
hu_tile (	
seat (
zimo (
qinjia (
liqi (
doras (	
li_doras	 (	
yiman
 (
count (
fans (2.lq.FanInfo

fu (
title (	

point_rong (
point_zimo_qin (
point_zimo_xian (
title_id (
	point_sum (
dadian (
baopai (
baopai_seats (
lines (	
tianming_bonus (
baida_changed (	
hu_tile_baiDa_changed (	"ß
TingPaiInfo
tile (	
haveyi (
yiman (
count (

fu (
biao_dora_count (

yiman_zimo (

count_zimo (
fu_zimo	 ("T
TingPaiDiscardInfo
tile (	
zhenting (
infos (2.lq.TingPaiInfo"Q
HunZhiYiJiBuffInfo
seat (
continue_deal_count (
overload ("
GameEnd
scores ("°
ActionSelectGap
	gap_types ()
	tingpais0 (2.lq.TingPaiDiscardInfo"
	tingpais1 (2.lq.TingPaiInfo,
	operation (2.lq.OptionalOperationList"Ω
RecordSelectGap
	gap_types (,
tingpai (2.lq.RecordSelectGap.TingPai,
	operation (2.lq.OptionalOperationList;
TingPai
seat ("
	tingpais1 (2.lq.TingPaiInfo"â
ActionChangeTile
in_tiles (	
in_tile_states (
	out_tiles (	
out_tile_states (
doras (	)
	tingpais0 (2.lq.TingPaiDiscardInfo"
	tingpais1 (2.lq.TingPaiInfo,
	operation (2.lq.OptionalOperationList
change_type	 ("ü
RecordChangeTile
doras (	-
tingpai (2.lq.RecordChangeTile.TingPai:
change_tile_infos (2.lq.RecordChangeTile.ChangeTile,
	operation (2.lq.OptionalOperationList
change_type (-

operations (2.lq.OptionalOperationList;
TingPai
seat ("
	tingpais1 (2.lq.TingPaiInfob

ChangeTile
in_tiles (	
in_tile_states (
	out_tiles (	
out_tile_states ("Â
ActionRevealTile
seat (
is_liqi (
is_wliqi (
moqie (
scores (
liqibang (,
	operation (2.lq.OptionalOperationList!
tingpais (2.lq.TingPaiInfo
tile	 (	
zhenting
 ("Ê
RecordRevealTile
seat (
is_liqi (
is_wliqi (
moqie (
scores (
liqibang (-

operations (2.lq.OptionalOperationList!
tingpais (2.lq.TingPaiInfo
tile	 (	
zhenting
 ("p
ActionUnveilTile
seat (
scores (
liqibang (,
	operation (2.lq.OptionalOperationList"p
RecordUnveilTile
seat (
scores (
liqibang (,
	operation (2.lq.OptionalOperationList"‘
ActionLockTile
seat (
scores (
liqibang (
tile (	,
	operation (2.lq.OptionalOperationList
zhenting (!
tingpais (2.lq.TingPaiInfo
doras (	

lock_state	 ("’
RecordLockTile
seat (
scores (
liqibang (
tile (	,
	operation (2.lq.OptionalOperationList
	zhentings (!
tingpais (2.lq.TingPaiInfo
doras (	

lock_state	 ("≥
ActionDiscardTile
seat (
tile (	
is_liqi (,
	operation (2.lq.OptionalOperationList
moqie (
zhenting (!
tingpais (2.lq.TingPaiInfo
doras (	
is_wliqi	 (

tile_state
 (
muyu (2.lq.MuyuInfo
revealed (
scores (
liqibang ($
	yongchang (2.lq.YongchangInfo2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo 
liqi_type_beishuizhizhan ("Ä
RecordDiscardTile
seat (
tile (	
is_liqi (
moqie (
zhenting (!
tingpais (2.lq.TingPaiInfo
doras (	
is_wliqi	 (-

operations
 (2.lq.OptionalOperationList

tile_state (
muyu (2.lq.MuyuInfo$
	yongchang (2.lq.YongchangInfo2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo 
liqi_type_beishuizhizhan ("’
ActionDealTile
seat (
tile (	
left_tile_count (,
	operation (2.lq.OptionalOperationList
liqi (2.lq.LiQiSuccess
doras (	
zhenting ((
tingpais (2.lq.TingPaiDiscardInfo

tile_state	 (
muyu
 (2.lq.MuyuInfo

tile_index (2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo"´
RecordDealTile
seat (
tile (	
left_tile_count (
liqi (2.lq.LiQiSuccess
doras (	
zhenting (,
	operation (2.lq.OptionalOperationList

tile_state	 (
muyu (2.lq.MuyuInfo

tile_index (2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo"ó
ActionFillAwaitingTiles
awaiting_tiles (	
left_tile_count (,
	operation (2.lq.OptionalOperationList
liqi (2.lq.LiQiSuccess"ó
RecordFillAwaitingTiles
awaiting_tiles (	
left_tile_count (,
	operation (2.lq.OptionalOperationList
liqi (2.lq.LiQiSuccess"É
ActionChiPengGang
seat (
type (
tiles (	
froms (
liqi (2.lq.LiQiSuccess,
	operation (2.lq.OptionalOperationList
zhenting ((
tingpais (2.lq.TingPaiDiscardInfo
tile_states	 (
muyu
 (2.lq.MuyuInfo
scores (
liqibang ($
	yongchang (2.lq.YongchangInfo2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo"Ÿ
RecordChiPengGang
seat (
type (
tiles (	
froms (
liqi (2.lq.LiQiSuccess
zhenting (,
	operation (2.lq.OptionalOperationList
tile_states	 (
muyu
 (2.lq.MuyuInfo
scores (
liqibang ($
	yongchang (2.lq.YongchangInfo2
hun_zhi_yi_ji_info (2.lq.HunZhiYiJiBuffInfo"7
ActionGangResult#

gang_infos (2.lq.ChuanmaGang"7
RecordGangResult#

gang_infos (2.lq.ChuanmaGang":
ActionGangResultEnd#

gang_infos (2.lq.ChuanmaGang":
RecordGangResultEnd#

gang_infos (2.lq.ChuanmaGang"Œ
ActionAnGangAddGang
seat (
type (
tiles (	,
	operation (2.lq.OptionalOperationList
doras (	
zhenting (!
tingpais (2.lq.TingPaiInfo
muyu	 (2.lq.MuyuInfo"ö
RecordAnGangAddGang
seat (
type (
tiles (	
doras (	-

operations (2.lq.OptionalOperationList
muyu (2.lq.MuyuInfo"Ã
ActionBaBei
seat (,
	operation (2.lq.OptionalOperationList
doras (	
zhenting (!
tingpais (2.lq.TingPaiInfo
moqie	 (

tile_state
 (
muyu (2.lq.MuyuInfo"ò
RecordBaBei
seat (
doras (	-

operations (2.lq.OptionalOperationList
moqie (

tile_state
 (
muyu (2.lq.MuyuInfo"Ü

ActionHule
hules (2.lq.HuleInfo

old_scores (
delta_scores (
wait_timeout (
scores (
gameend (2.lq.GameEnd
doras (	
muyu (2.lq.MuyuInfo
baopai	 (2
hun_zhi_yi_ji_info
 (2.lq.HunZhiYiJiBuffInfo"Ü

RecordHule
hules (2.lq.HuleInfo

old_scores (
delta_scores (
wait_timeout (
scores (
gameend (2.lq.GameEnd
doras (	
muyu (2.lq.MuyuInfo
baopai	 (2
hun_zhi_yi_ji_info
 (2.lq.HunZhiYiJiBuffInfo"∆
HuInfoXueZhanMid
seat (

hand_count (
hand (	
ming (	
hu_tile (	
zimo (
yiman (
count (
fans	 (2.lq.FanInfo

fu
 (
title_id ("—
ActionHuleXueZhanMid#
hules (2.lq.HuInfoXueZhanMid

old_scores (
delta_scores (
scores (
doras (	
muyu (2.lq.MuyuInfo
liqi	 (2.lq.LiQiSuccess
zhenting
 ("—
RecordHuleXueZhanMid#
hules (2.lq.HuInfoXueZhanMid

old_scores (
delta_scores (
scores (
doras (	
muyu (2.lq.MuyuInfo
liqi	 (2.lq.LiQiSuccess
zhenting
 ("˘
ActionHuleXueZhanEnd#
hules (2.lq.HuInfoXueZhanMid

old_scores (
delta_scores (
scores (
wait_timeout (
gameend (2.lq.GameEnd
doras (	
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"˘
RecordHuleXueZhanEnd#
hules (2.lq.HuInfoXueZhanMid

old_scores (
delta_scores (
scores (
wait_timeout (
gameend (2.lq.GameEnd
doras (	
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"Œ
ActionLiuJu
type (
gameend (2.lq.GameEnd
seat (
tiles (	
liqi (2.lq.LiQiSuccess
allplayertiles (	
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"Œ
RecordLiuJu
type (
gameend (2.lq.GameEnd
seat (
tiles (	
liqi (2.lq.LiQiSuccess
allplayertiles (	
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"g
NoTilePlayerInfo
tingpai (
hand (	
tings (2.lq.TingPaiInfo
already_hule ("°
NoTileScoreInfo
seat (

old_scores (
delta_scores (
hand (	
ming (	
doras (	
score (
taxes (
lines	 (	"¬
ActionNoTile
liujumanguan (%
players (2.lq.NoTilePlayerInfo#
scores (2.lq.NoTileScoreInfo
gameend (
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"¬
RecordNoTile
liujumanguan (%
players (2.lq.NoTilePlayerInfo#
scores (2.lq.NoTileScoreInfo
gameend (
muyu (2.lq.MuyuInfo#
hules_history	 (2.lq.HuleInfo"
PlayerLeaving
seat ("[
ReqRequestConnection
type (
route_id (	
	timestamp (
platform (	"S
ResRequestConnection
error (2	.lq.Error
	timestamp (
result ("G
ReqRequestRouteChange
before (	
route_id (	
type ("A
ResRequestRouteChange
error (2	.lq.Error
result ("f
ReqHeartbeat
delay (
no_operation_counter (
platform (
network_quality ("(
ResHeartbeat
error (2	.lq.Error*=
GamePlayerState
NULL 
AUTH
SYNCING	
READY2äŸ
Lobby;
fetchConnectionInfo.lq.ReqCommon.lq.ResConnectionInfo6
fetchQueueInfo.lq.ReqCommon.lq.ResFetchQueueInfo+
cancelQueue.lq.ReqCommon.lq.ResCommon5
openidCheck.lq.ReqOpenidCheck.lq.ResOauth2Check4
signup.lq.ReqSignupAccount.lq.ResSignupAccount#
login.lq.ReqLogin.lq.ResLogin2
prepareLogin.lq.ReqPrepareLogin.lq.ResCommon,
	fastLogin.lq.ReqCommon.lq.ResFastLogin,
	fetchInfo.lq.ReqCommon.lq.ResFetchInfo,
loginSuccess.lq.ReqCommon.lq.ResCommonN
fetchServerMaintenanceInfo.lq.ReqCommon!.lq.ResFetchServerMaintenanceInfo-

emailLogin.lq.ReqEmailLogin.lq.ResLogin2

oauth2Auth.lq.ReqOauth2Auth.lq.ResOauth2Auth5
oauth2Check.lq.ReqOauth2Check.lq.ResOauth2Check8
oauth2Signup.lq.ReqOauth2Signup.lq.ResOauth2Signup/
oauth2Login.lq.ReqOauth2Login.lq.ResLogin5
dmmPreLogin.lq.ReqDMMPreLogin.lq.ResDMMPreLoginD
createPhoneVerifyCode.lq.ReqCreatePhoneVerifyCode.lq.ResCommonD
createEmailVerifyCode.lq.ReqCreateEmailVerifyCode.lq.ResCommonN
verfifyCodeForSecure.lq.ReqVerifyCodeForSecure.lq.ResVerfiyCodeForSecure8
bindPhoneNumber.lq.ReqBindPhoneNumber.lq.ResCommon<
unbindPhoneNumber.lq.ReqUnbindPhoneNumber.lq.ResCommon@
fetchPhoneLoginBind.lq.ReqCommon.lq.ResFetchPhoneLoginBindB
createPhoneLoginBind.lq.ReqCreatePhoneLoginBind.lq.ResCommon,
	bindEmail.lq.ReqBindEmail.lq.ResCommon6
modifyPassword.lq.ReqModifyPassword.lq.ResCommon0
bindAccount.lq.ReqBindAccount.lq.ResCommon&
logout.lq.ReqLogout.lq.ResLogout*
heatbeat.lq.ReqHeatBeat.lq.ResCommonT
searchAccountByEid.lq.ReqSearchAccountByEidLobby.lq.ResSearchAccountbyEidLobby,
	loginBeat.lq.ReqLoginBeat.lq.ResCommon6
createNickname.lq.ReqCreateNickname.lq.ResCommon6
modifyNickname.lq.ReqModifyNickname.lq.ResCommon6
modifyBirthday.lq.ReqModifyBirthday.lq.ResCommon+
	fetchRoom.lq.ReqCommon.lq.ResSelfRoom8
fetchGamingInfo.lq.ReqCommon.lq.ResFetchGamingInfo2

createRoom.lq.ReqCreateRoom.lq.ResCreateRoom,
joinRoom.lq.ReqJoinRoom.lq.ResJoinRoom)
	leaveRoom.lq.ReqCommon.lq.ResCommon,
	readyPlay.lq.ReqRoomReady.lq.ResCommon4
dressingStatus.lq.ReqRoomDressing.lq.ResCommon,
	startRoom.lq.ReqRoomStart.lq.ResCommon6
roomKickPlayer.lq.ReqRoomKickPlayer.lq.ResCommon.

modifyRoom.lq.ReqModifyRoom.lq.ResCommon2
addRoomRobot.lq.ReqAddRoomRobot.lq.ResCommon1
	matchGame.lq.ReqJoinMatchQueue.lq.ResCommon5
cancelMatch.lq.ReqCancelMatchQueue.lq.ResCommon:
fetchAccountInfo.lq.ReqAccountInfo.lq.ResAccountInfo2
changeAvatar.lq.ReqChangeAvatar.lq.ResCommon4
receiveVersionReward.lq.ReqCommon.lq.ResCommonU
fetchAccountStatisticInfo.lq.ReqAccountStatisticInfo.lq.ResAccountStatisticInfoT
fetchAccountChallengeRankInfo.lq.ReqAccountInfo.lq.ResAccountChallengeRankInfoG
fetchAccountCharacterInfo.lq.ReqCommon.lq.ResAccountCharacterInfo8
shopPurchase.lq.ReqShopPurchase.lq.ResShopPurchase7
fetchGameRecord.lq.ReqGameRecord.lq.ResGameRecord2
readGameRecord.lq.ReqGameRecord.lq.ResCommonC
fetchGameRecordList.lq.ReqGameRecordList.lq.ResGameRecordListI
fetchGameRecordListV2.lq.ReqGameRecordListV2.lq.ResGameRecordListV2O
fetchNextGameRecordList.lq.ReqNextGameRecordList.lq.ResNextGameRecordListM
fetchCollectedGameRecordList.lq.ReqCommon.lq.ResCollectedGameRecordListL
fetchGameRecordsDetail.lq.ReqGameRecordsDetail.lq.ResGameRecordsDetailR
fetchGameRecordsDetailV2.lq.ReqGameRecordsDetailV2.lq.ResGameRecordsDetailV2V
addCollectedGameRecord.lq.ReqAddCollectedGameRecord.lq.ResAddCollectedGameRecord_
removeCollectedGameRecord .lq.ReqRemoveCollectedGameRecord .lq.ResRemoveCollectedGameRecordt
 changeCollectedGameRecordRemarks'.lq.ReqChangeCollectedGameRecordRemarks'.lq.ResChangeCollectedGameRecordRemarksI
fetchLevelLeaderboard.lq.ReqLevelLeaderboard.lq.ResLevelLeaderboardU
fetchChallengeLeaderboard.lq.ReqChallangeLeaderboard.lq.ResChallengeLeaderboardO
fetchMutiChallengeLevel.lq.ReqMutiChallengeLevel.lq.ResMutiChallengeLevelI
fetchMultiAccountBrief.lq.ReqMultiAccountId.lq.ResMultiAccountBrief3
fetchFriendList.lq.ReqCommon.lq.ResFriendList=
fetchFriendApplyList.lq.ReqCommon.lq.ResFriendApplyList0
applyFriend.lq.ReqApplyFriend.lq.ResCommon<
handleFriendApply.lq.ReqHandleFriendApply.lq.ResCommon2
removeFriend.lq.ReqRemoveFriend.lq.ResCommonG
searchAccountById.lq.ReqSearchAccountById.lq.ResSearchAccountByIdV
searchAccountByPattern.lq.ReqSearchAccountByPattern.lq.ResSearchAccountByPattern=
fetchAccountState.lq.ReqAccountList.lq.ResAccountStates-
fetchBagInfo.lq.ReqCommon.lq.ResBagInfo.

useBagItem.lq.ReqUseBagItem.lq.ResCommon6
openManualItem.lq.ReqOpenManualItem.lq.ResCommonP
openRandomRewardItem.lq.ReqOpenRandomRewardItem.lq.ResOpenRandomRewardItemG
openAllRewardItem.lq.ReqOpenAllRewardItem.lq.ResOpenAllRewardItem2
composeShard.lq.ReqComposeShard.lq.ResCommonB
fetchAnnouncement.lq.ReqFetchAnnouncement.lq.ResAnnouncement:
readAnnouncement.lq.ReqReadAnnouncement.lq.ResCommon/
fetchMailInfo.lq.ReqCommon.lq.ResMailInfo*
readMail.lq.ReqReadMail.lq.ResCommon.

deleteMail.lq.ReqDeleteMail.lq.ResCommon>
takeAttachmentFromMail.lq.ReqTakeAttachment.lq.ResCommon\
receiveAchievementReward.lq.ReqReceiveAchievementReward.lq.ResReceiveAchievementRewardk
receiveAchievementGroupReward$.lq.ReqReceiveAchievementGroupReward$.lq.ResReceiveAchievementGroupRewardB
fetchAchievementRate.lq.ReqCommon.lq.ResFetchAchievementRate5
fetchAchievement.lq.ReqCommon.lq.ResAchievement.

buyShiLian.lq.ReqBuyShiLian.lq.ResCommon,
matchShiLian.lq.ReqCommon.lq.ResCommon-
goNextShiLian.lq.ReqCommon.lq.ResCommon<
updateClientValue.lq.ReqUpdateClientValue.lq.ResCommon5
fetchClientValue.lq.ReqCommon.lq.ResClientValue4
clientMessage.lq.ReqClientMessage.lq.ResCommonI
fetchCurrentMatchInfo.lq.ReqCurrentMatchInfo.lq.ResCurrentMatchInfo2
userComplain.lq.ReqUserComplain.lq.ResCommon;
fetchReviveCoinInfo.lq.ReqCommon.lq.ResReviveCoinInfo.
gainReviveCoin.lq.ReqCommon.lq.ResCommon1
fetchDailyTask.lq.ReqCommon.lq.ResDailyTaskD
refreshDailyTask.lq.ReqRefreshDailyTask.lq.ResRefreshDailyTask5
useGiftCode.lq.ReqUseGiftCode.lq.ResUseGiftCodeC
useSpecialGiftCode.lq.ReqUseGiftCode.lq.ResUseSpecialGiftCode1
fetchTitleList.lq.ReqCommon.lq.ResTitleList*
useTitle.lq.ReqUseTitle.lq.ResCommon<
sendClientMessage.lq.ReqSendClientMessage.lq.ResCommon=
fetchGameLiveInfo.lq.ReqGameLiveInfo.lq.ResGameLiveInfoR
fetchGameLiveLeftSegment.lq.ReqGameLiveLeftSegment.lq.ResGameLiveLeftSegment=
fetchGameLiveList.lq.ReqGameLiveList.lq.ResGameLiveList;
fetchCommentSetting.lq.ReqCommon.lq.ResCommentSettingB
updateCommentSetting.lq.ReqUpdateCommentSetting.lq.ResCommonD
fetchCommentList.lq.ReqFetchCommentList.lq.ResFetchCommentListM
fetchCommentContent.lq.ReqFetchCommentContent.lq.ResFetchCommentContent2
leaveComment.lq.ReqLeaveComment.lq.ResCommon4
deleteComment.lq.ReqDeleteComment.lq.ResCommon<
updateReadComment.lq.ReqUpdateReadComment.lq.ResCommonJ
fetchRollingNotice.lq.ReqFetchRollingNotice.lq.ResFetchRollingNotice@
fetchMaintainNotice.lq.ReqCommon.lq.ResFetchMaintainNotice3
fetchServerTime.lq.ReqCommon.lq.ResServerTimeW
fetchPlatformProducts.lq.ReqPlatformBillingProducts.lq.ResPlatformBillingProducts=
fetchRandomCharacter.lq.ReqCommon.lq.ResRandomCharacter;
setRandomCharacter.lq.ReqRandomCharacter.lq.ResCommonD
cancelGooglePlayOrder.lq.ReqCancelGooglePlayOrder.lq.ResCommon/
	openChest.lq.ReqOpenChest.lq.ResOpenChestD
buyFromChestShop.lq.ReqBuyFromChestShop.lq.ResBuyFromChestShop=
fetchDailySignInInfo.lq.ReqCommon.lq.ResDailySignInInfo-
doDailySignIn.lq.ReqCommon.lq.ResCommonD
doActivitySignIn.lq.ReqDoActivitySignIn.lq.ResDoActivitySignIn9
fetchCharacterInfo.lq.ReqCommon.lq.ResCharacterInfo@
updateCharacterSort.lq.ReqUpdateCharacterSort.lq.ResCommon@
changeMainCharacter.lq.ReqChangeMainCharacter.lq.ResCommon@
changeCharacterSkin.lq.ReqChangeCharacterSkin.lq.ResCommon@
changeCharacterView.lq.ReqChangeCharacterView.lq.ResCommonJ
setHiddenCharacter.lq.ReqSetHiddenCharacter.lq.ResSetHiddenCharacterM
sendGiftToCharacter.lq.ReqSendGiftToCharacter.lq.ResSendGiftToCharacter*
sellItem.lq.ReqSellItem.lq.ResCommon3
fetchCommonView.lq.ReqCommon.lq.ResCommonView:
changeCommonView.lq.ReqChangeCommonView.lq.ResCommon8
saveCommonViews.lq.ReqSaveCommonViews.lq.ResCommon:
fetchCommonViews.lq.ReqCommonViews.lq.ResCommonViews;
fetchAllCommonViews.lq.ReqCommon.lq.ResAllcommonViews4
useCommonView.lq.ReqUseCommonView.lq.ResCommonD
upgradeCharacter.lq.ReqUpgradeCharacter.lq.ResUpgradeCharacter9
addFinishedEnding.lq.ReqFinishedEnding.lq.ResCommon;
receiveEndingReward.lq.ReqFinishedEnding.lq.ResCommon4
gameMasterCommand.lq.ReqGMCommand.lq.ResCommon/
fetchShopInfo.lq.ReqCommon.lq.ResShopInfo5
buyFromShop.lq.ReqBuyFromShop.lq.ResBuyFromShop.

buyFromZHP.lq.ReqBuyFromZHP.lq.ResCommon;
refreshZHPShop.lq.ReqReshZHPShop.lq.ResRefreshZHPShop=
fetchMonthTicketInfo.lq.ReqCommon.lq.ResMonthTicketInfo6
payMonthTicket.lq.ReqCommon.lq.ResPayMonthTicket:
exchangeCurrency.lq.ReqExchangeCurrency.lq.ResCommon<
exchangeChestStone.lq.ReqExchangeCurrency.lq.ResCommon9
exchangeDiamond.lq.ReqExchangeCurrency.lq.ResCommon;
fetchServerSettings.lq.ReqCommon.lq.ResServerSettings=
fetchAccountSettings.lq.ReqCommon.lq.ResAccountSettingsD
updateAccountSettings.lq.ReqUpdateAccountSettings.lq.ResCommon=
fetchModNicknameTime.lq.ReqCommon.lq.ResModNicknameTimeY
createWechatNativeOrder.lq.ReqCreateWechatNativeOrder.lq.ResCreateWechatNativeOrderP
createWechatAppOrder.lq.ReqCreateWechatAppOrder.lq.ResCreateWechatAppOrderG
createAlipayOrder.lq.ReqCreateAlipayOrder.lq.ResCreateAlipayOrderS
createAlipayScanOrder.lq.ReqCreateAlipayScanOrder.lq.ResCreateAlipayScanOrderP
createAlipayAppOrder.lq.ReqCreateAlipayAppOrder.lq.ResCreateAlipayAppOrderY
createJPCreditCardOrder.lq.ReqCreateJPCreditCardOrder.lq.ResCreateJPCreditCardOrderM
createJPPaypalOrder.lq.ReqCreateJPPaypalOrder.lq.ResCreateJPPaypalOrderA
createJPAuOrder.lq.ReqCreateJPAuOrder.lq.ResCreateJPAuOrderM
createJPDocomoOrder.lq.ReqCreateJPDocomoOrder.lq.ResCreateJPDocomoOrderS
createJPWebMoneyOrder.lq.ReqCreateJPWebMoneyOrder.lq.ResCreateJPWebMoneyOrderS
createJPSoftbankOrder.lq.ReqCreateJPSoftbankOrder.lq.ResCreateJPSoftbankOrderM
createJPPayPayOrder.lq.ReqCreateJPPayPayOrder.lq.ResCreateJPPayPayOrderh
fetchJPCommonCreditCardOrder#.lq.ReqFetchJPCommonCreditCardOrder#.lq.ResFetchJPCommonCreditCardOrderD
createJPGMOOrder.lq.ReqCreateJPGMOOrder.lq.ResCreateJPGMOOrderM
createENPaypalOrder.lq.ReqCreateENPaypalOrder.lq.ResCreateENPaypalOrderY
createENMasterCardOrder.lq.ReqCreateENMasterCardOrder.lq.ResCreateENMasterCardOrderG
createENVisaOrder.lq.ReqCreateENVisaOrder.lq.ResCreateENVisaOrderD
createENJCBOrder.lq.ReqCreateENJCBOrder.lq.ResCreateENJCBOrderM
createENAlipayOrder.lq.ReqCreateENAlipayOrder.lq.ResCreateENAlipayOrderM
createKRPaypalOrder.lq.ReqCreateKRPaypalOrder.lq.ResCreateKRPaypalOrderY
createKRMasterCardOrder.lq.ReqCreateKRMasterCardOrder.lq.ResCreateKRMasterCardOrderG
createKRVisaOrder.lq.ReqCreateKRVisaOrder.lq.ResCreateKRVisaOrderD
createKRJCBOrder.lq.ReqCreateKRJCBOrder.lq.ResCreateKRJCBOrderM
createKRAlipayOrder.lq.ReqCreateKRAlipayOrder.lq.ResCreateKRAlipayOrder>
createDMMOrder.lq.ReqCreateDMMOrder.lq.ResCreateDmmOrder>
createIAPOrder.lq.ReqCreateIAPOrder.lq.ResCreateIAPOrderD
createSteamOrder.lq.ReqCreateSteamOrder.lq.ResCreateSteamOrder:
verifySteamOrder.lq.ReqVerifySteamOrder.lq.ResCommonN
createMyCardAndroidOrder.lq.ReqCreateMyCardOrder.lq.ResCreateMyCardOrderJ
createMyCardWebOrder.lq.ReqCreateMyCardOrder.lq.ResCreateMyCardOrderG
createPaypalOrder.lq.ReqCreatePaypalOrder.lq.ResCreatePaypalOrderG
createXsollaOrder.lq.ReqCreateXsollaOrder.lq.ResCreateXsollaOrderI
createXsollaV4Order.lq.ReqCreateXsollaOrder.lq.ResCreateXsollaOrder<
verifyMyCardOrder.lq.ReqVerifyMyCardOrder.lq.ResCommonP
verificationIAPOrder.lq.ReqVerificationIAPOrder.lq.ResVerificationIAPOrderJ
createYostarSDKOrder.lq.ReqCreateYostarOrder.lq.ResCreateYostarOrderJ
createBillingOrder.lq.ReqCreateBillingOrder.lq.ResCreateBillingOrderB
solveGooglePlayOrder.lq.ReqSolveGooglePlayOrder.lq.ResCommonE
solveGooglePayOrderV3.lq.ReqSolveGooglePlayOrderV3.lq.ResCommon:
deliverAA32Order.lq.ReqDeliverAA32Order.lq.ResCommon'
	fetchMisc.lq.ReqCommon.lq.ResMisc8
modifySignature.lq.ReqModifySignature.lq.ResCommon3
fetchIDCardInfo.lq.ReqCommon.lq.ResIDCardInfo:
updateIDCardInfo.lq.ReqUpdateIDCardInfo.lq.ResCommon1
fetchVipReward.lq.ReqCommon.lq.ResVipReward4
gainVipReward.lq.ReqGainVipReward.lq.ResCommon:
fetchRefundOrder.lq.ReqCommon.lq.ResFetchRefundOrderb
fetchCustomizedContestList!.lq.ReqFetchCustomizedContestList!.lq.ResFetchCustomizedContestListn
fetchCustomizedContestAuthInfo%.lq.ReqFetchCustomizedContestAuthInfo%.lq.ResFetchCustomizedContestAuthInfoV
enterCustomizedContest.lq.ReqEnterCustomizedContest.lq.ResEnterCustomizedContest6
leaveCustomizedContest.lq.ReqCommon.lq.ResCommont
 fetchCustomizedContestOnlineInfo'.lq.ReqFetchCustomizedContestOnlineInfo'.lq.ResFetchCustomizedContestOnlineInfow
!fetchCustomizedContestByContestId(.lq.ReqFetchCustomizedContestByContestId(.lq.ResFetchCustomizedContestByContestIdY
signupCustomizedContest.lq.ReqSignupCustomizedContest.lq.ResSignupCustomizedContestF
startCustomizedContest.lq.ReqStartCustomizedContest.lq.ResCommonD
stopCustomizedContest.lq.ReqStopCustomizedContest.lq.ResCommonk
joinCustomizedContestChatRoom$.lq.ReqJoinCustomizedContestChatRoom$.lq.ResJoinCustomizedContestChatRoom>
leaveCustomizedContestChatRoom.lq.ReqCommon.lq.ResCommon6
sayChatMessage.lq.ReqSayChatMessage.lq.ResCommonw
!fetchCustomizedContestGameRecords(.lq.ReqFetchCustomizedContestGameRecords(.lq.ResFetchCustomizedContestGameRecordsz
"fetchCustomizedContestGameLiveList).lq.ReqFetchCustomizedContestGameLiveList).lq.ResFetchCustomizedContestGameLiveListH
followCustomizedContest.lq.ReqTargetCustomizedContest.lq.ResCommonJ
unfollowCustomizedContest.lq.ReqTargetCustomizedContest.lq.ResCommonP
fetchContestTeamRank.lq.ReqFetchContestTeamRank.lq.ResFetchContestTeamRankV
fetchContestTeamMember.lq.ReqFetchContestTeamMember.lq.ResFetchContestTeamMember^
fetchContestTeamPlayerRank!.lq.ReqFetchContestTeamPlayerRank.lq.ResFetchContestPlayerRankV
fetchContestPlayerRank.lq.ReqFetchContestPlayerRank.lq.ResFetchContestPlayerRank7
fetchActivityList.lq.ReqCommon.lq.ResActivityListE
fetchAccountActivityData.lq.ReqCommon.lq.ResAccountActivityDataP
exchangeActivityItem.lq.ReqExchangeActivityItem.lq.ResExchangeActivityItemB
completeActivityTask.lq.ReqCompleteActivityTask.lq.ResCommonL
completeActivityTaskBatch .lq.ReqCompleteActivityTaskBatch.lq.ResCommonF
completeActivityFlipTask.lq.ReqCompleteActivityTask.lq.ResCommonH
completePeriodActivityTask.lq.ReqCompleteActivityTask.lq.ResCommonX
completePeriodActivityTaskBatch&.lq.ReqCompletePeriodActivityTaskBatch.lq.ResCommonH
completeRandomActivityTask.lq.ReqCompleteActivityTask.lq.ResCommonR
completeRandomActivityTaskBatch .lq.ReqCompleteActivityTaskBatch.lq.ResCommonY
receiveActivityFlipTask.lq.ReqReceiveActivityFlipTask.lq.ResReceiveActivityFlipTask_
completeSegmentTaskReward .lq.ReqCompleteSegmentTaskReward .lq.ResCompleteSegmentTaskRewardS
fetchActivityFlipInfo.lq.ReqFetchActivityFlipInfo.lq.ResFetchActivityFlipInfo^
"gainAccumulatedPointActivityReward).lq.ReqGainAccumulatedPointActivityReward.lq.ResCommonR
gainMultiPointActivityReward#.lq.ReqGainMultiPointActivityReward.lq.ResCommon_
fetchRankPointLeaderboard .lq.ReqFetchRankPointLeaderboard .lq.ResFetchRankPointLeaderboard@
gainRankPointReward.lq.ReqGainRankPointReward.lq.ResCommonI
richmanActivityNextMove.lq.ReqRichmanNextMove.lq.ResRichmanNextMoveP
richmanAcitivitySpecialMove.lq.ReqRichmanSpecialMove.lq.ResRichmanNextMoveL
richmanActivityChestInfo.lq.ReqRichmanChestInfo.lq.ResRichmanChestInfoS
createGameObserveAuth.lq.ReqCreateGameObserveAuth.lq.ResCreateGameObserveAuthV
refreshGameObserveAuth.lq.ReqRefreshGameObserveAuth.lq.ResRefreshGameObserveAuth7
fetchActivityBuff.lq.ReqCommon.lq.ResActivityBuffF
upgradeActivityBuff.lq.ReqUpgradeActivityBuff.lq.ResActivityBuffP
upgradeActivityLevel.lq.ReqUpgradeActivityLevel.lq.ResUpgradeActivityLevelh
receiveUpgradeActivityReward#.lq.ReqReceiveUpgradeActivityReward#.lq.ResReceiveUpgradeActivityReward:
upgradeChallenge.lq.ReqCommon.lq.ResUpgradeChallenge:
refreshChallenge.lq.ReqCommon.lq.ResRefreshChallenge>
fetchChallengeInfo.lq.ReqCommon.lq.ResFetchChallengeInfoN
forceCompleteChallengeTask!.lq.ReqForceCompleteChallengeTask.lq.ResCommonA
fetchChallengeSeason.lq.ReqCommon.lq.ResChallengeSeasonInfob
receiveChallengeRankReward!.lq.ReqReceiveChallengeRankReward!.lq.ResReceiveChallengeRankReward6
fetchABMatchInfo.lq.ReqCommon.lq.ResFetchABMatch2
buyInABMatch.lq.ReqBuyInABMatch.lq.ResCommon4
receiveABMatchReward.lq.ReqCommon.lq.ResCommon+
quitABMatch.lq.ReqCommon.lq.ResCommon<
startUnifiedMatch.lq.ReqStartUnifiedMatch.lq.ResCommon>
cancelUnifiedMatch.lq.ReqCancelUnifiedMatch.lq.ResCommon@
fetchGamePointRank.lq.ReqGamePointRank.lq.ResGamePointRankM
fetchSelfGamePointRank.lq.ReqGamePointRank.lq.ResFetchSelfGamePointRank)
readSNS.lq.ReqReadSNS.lq.ResReadSNS,
replySNS.lq.ReqReplySNS.lq.ResReplySNS)
likeSNS.lq.ReqLikeSNS.lq.ResLikeSNS)
digMine.lq.ReqDigMine.lq.ResDigMineD
fetchLastPrivacy.lq.ReqFetchLastPrivacy.lq.ResFetchLastPrivacy2
checkPrivacy.lq.ReqCheckPrivacy.lq.ResCommonS
fetchRPGBattleHistory.lq.ReqFetchRPGBattleHistory.lq.ResFetchRPGBattleHistoryW
fetchRPGBattleHistoryV2.lq.ReqFetchRPGBattleHistory.lq.ResFetchRPGBattleHistoryV2G
receiveRPGRewards.lq.ReqReceiveRPGRewards.lq.ResReceiveRPGRewardsE
receiveRPGReward.lq.ReqReceiveRPGReward.lq.ResReceiveRPGRewards6
buyArenaTicket.lq.ReqBuyArenaTicket.lq.ResCommon.

enterArena.lq.ReqEnterArena.lq.ResCommon<
receiveArenaReward.lq.ReqArenaReward.lq.ResArenaReward8
fetchOBToken.lq.ReqFetchOBToken.lq.ResFetchOBTokenY
receiveCharacterRewards.lq.ReqReceiveCharacterRewards.lq.ResReceiveCharacterRewardsD
feedActivityFeed.lq.ReqFeedActivityFeed.lq.ResFeedActivityFeed\
sendActivityGiftToFriend.lq.ReqSendActivityGiftToFriend.lq.ResSendActivityGiftToFriend@
receiveActivityGift.lq.ReqReceiveActivityGift.lq.ResCommonV
receiveAllActivityGift.lq.ReqReceiveAllActivityGift.lq.ResReceiveAllActivityGifte
fetchFriendGiftActivityData".lq.ReqFetchFriendGiftActivityData".lq.ResFetchFriendGiftActivityDataD
openPreChestItem.lq.ReqOpenPreChestItem.lq.ResOpenPreChestItemG
fetchVoteActivity.lq.ReqFetchVoteActivity.lq.ResFetchVoteActivity8
voteActivity.lq.ReqVoteActivity.lq.ResVoteActivity>
unlockActivitySpot.lq.ReqUnlockActivitySpot.lq.ResCommonJ
unlockActivitySpotEnding.lq.ReqUnlockActivitySpotEnding.lq.ResCommon_
receiveActivitySpotReward .lq.ReqReceiveActivitySpotReward .lq.ResReceiveActivitySpotReward4
deleteAccount.lq.ReqCommon.lq.ResDeleteAccount3
cancelDeleteAccount.lq.ReqCommon.lq.ResCommon,
	logReport.lq.ReqLogReport.lq.ResCommon.

bindOauth2.lq.ReqBindOauth2.lq.ResCommon9
fetchOauth2Info.lq.ReqFetchOauth2.lq.ResFetchOauth28
setLoadingImage.lq.ReqSetLoadingImage.lq.ResCommon<
fetchShopInterval.lq.ReqCommon.lq.ResFetchShopIntervalD
fetchActivityInterval.lq.ReqCommon.lq.ResFetchActivityInterval<
fetchRecentFriend.lq.ReqCommon.lq.ResFetchrecentFriend/
	openGacha.lq.ReqOpenGacha.lq.ResOpenGacha0
taskRequest.lq.ReqTaskRequest.lq.ResCommonY
simulationActivityTrain.lq.ReqSimulationActivityTrain.lq.ResSimulationActivityTrain_
fetchSimulationGameRecord .lq.ReqFetchSimulationGameRecord .lq.ResFetchSimulationGameRecorde
startSimulationActivityGame".lq.ReqStartSimulationActivityGame".lq.ResStartSimulationActivityGameY
fetchSimulationGameRank.lq.ReqFetchSimulationGameRank.lq.ResFetchSimulationGameRankV
generateCombiningCraft.lq.ReqGenerateCombiningCraft.lq.ResGenerateCombiningCraftJ
moveCombiningCraft.lq.ReqMoveCombiningCraft.lq.ResMoveCombiningCraftS
combiningRecycleCraft.lq.ReqCombiningRecycleCraft.lq.ResCombiningRecycleCraftY
recoverCombiningRecycle.lq.ReqRecoverCombiningRecycle.lq.ResRecoverCombiningRecycleP
finishCombiningOrder.lq.ReqFinishCombiningOrder.lq.ResFinishCombiningOrderF
upgradeVillageBuilding.lq.ReqUpgradeVillageBuilding.lq.ResCommonh
receiveVillageBuildingReward#.lq.ReqReceiveVillageBuildingReward#.lq.ResReceiveVillageBuildingReward:
startVillageTrip.lq.ReqStartVillageTrip.lq.ResCommon\
receiveVillageTripReward.lq.ReqReceiveVillageTripReward.lq.ResReceiveVillageTripRewardM
completeVillageTask.lq.ReqCompleteVillageTask.lq.ResCompleteVillageTaskP
getFriendVillageData.lq.ReqGetFriendVillageData.lq.ResGetFriendVillageDataD
setVillageWorker.lq.ReqSetVillageWorker.lq.ResSetVillageWorkerD
nextRoundVillage.lq.ReqNextRoundVillage.lq.ResNextRoundVillageb
shootActivityAttackEnemies!.lq.ReqShootActivityAttackEnemies!.lq.ResShootActivityAttackEnemiesq
resolveFestivalActivityProposal&.lq.ReqResolveFestivalActivityProposal&.lq.ResResolveFestivalActivityProposalh
resolveFestivalActivityEvent#.lq.ReqResolveFestivalActivityEvent#.lq.ResResolveFestivalActivityEventM
buyFestivalProposal.lq.ReqBuyFestivalProposal.lq.ResBuyFestivalProposal>
islandActivityMove.lq.ReqIslandActivityMove.lq.ResCommon<
islandActivityBuy.lq.ReqIslandActivityBuy.lq.ResCommon>
islandActivitySell.lq.ReqIslandActivitySell.lq.ResCommonD
islandActivityTidyBag.lq.ReqIslandActivityTidyBag.lq.ResCommonP
islandActivityUnlockBagGrid".lq.ReqIslandActivityUnlockBagGrid.lq.ResCommonY
createCustomizedContest.lq.ReqCreateCustomizedContest.lq.ResCreateCustomizedContestw
!fetchManagerCustomizedContestList(.lq.ReqFetchmanagerCustomizedContestList(.lq.ResFetchManagerCustomizedContestListk
fetchManagerCustomizedContest$.lq.ReqFetchManagerCustomizedContest$.lq.ResFetchManagerCustomizedContestV
updateManagerCustomizedContest%.lq.ReqUpdateManagerCustomizedContest.lq.ResCommonP
fetchReadyPlayerList.lq.ReqFetchReadyPlayerList.lq.ResFetchReadyPlayerList6
createGamePlan.lq.ReqCreateGamePlan.lq.ResCommonX
generateContestManagerLoginCode.lq.ReqCommon&.lq.ResGenerateContestManagerLoginCodeY
fetchAmuletActivityData.lq.ReqFetchAmuletActivityData.lq.ResFetchAmuletActivityData\
amuletActivityFetchBrief.lq.ReqAmuletActivityFetchBrief.lq.ResAmuletActivityFetchBriefU
amuletActivityStartGame.lq.ReqAmuletActivityStartGame.lq.ResAmuletEventResponseQ
amuletActivityOperate.lq.ReqAmuletActivityOperate.lq.ResAmuletEventResponseQ
amuletActivityUpgrade.lq.ReqAmuletActivityUpgrade.lq.ResAmuletEventResponseI
amuletActivityBuy.lq.ReqAmuletActivityBuy.lq.ResAmuletEventResponseW
amuletActivitySelectPack.lq.ReqAmuletActivitySelectPack.lq.ResAmuletEventResponseW
amuletActivitySellEffect.lq.ReqAmuletActivitySellEffect.lq.ResAmuletEventResponseW
amuletActivityEffectSort.lq.ReqAmuletActivityEffectSort.lq.ResAmuletEventResponseB
amuletActivityGiveup.lq.ReqAmuletActivityGiveup.lq.ResCommonY
amuletActivityRefreshShop .lq.ReqAmuletActivityRefreshShop.lq.ResAmuletEventResponsec
amuletActivitySelectFreeEffect%.lq.ReqAmuletActivitySelectFreeEffect.lq.ResAmuletEventResponsea
amuletActivityUpgradeShopBuff$.lq.ReqAmuletActivityUpgradeShopBuff.lq.ResAmuletEventResponseY
amuletActivityEndShopping .lq.ReqAmuletActivityEndShopping.lq.ResAmuletEventResponseP
amuletActivitySetSkillLevel".lq.ReqAmuletActivitySetSkillLevel.lq.ResCommonN
amuletActivityMaintainInfo.lq.ReqCommon!.lq.ResAmuletActivityMaintainInfoc
amuletActivitySelectRewardPack%.lq.ReqAmuletActivitySelectRewardPack.lq.ResAmuletEventResponseV
amuletActivitySelectBookEffect%.lq.ReqAmuletActivitySelectBookEffect.lq.ResCommon@
storyActivityUnlock.lq.ReqStoryActivityUnlock.lq.ResCommonL
storyActivityUnlockEnding .lq.ReqStoryActivityUnlockEnding.lq.ResCommon_
 storyActivityReceiveEndingReward'.lq.ReqStoryActivityReceiveEndingReward.lq.ResStoryReward_
 storyActivityReceiveFinishReward'.lq.ReqStoryActivityReceiveFinishReward.lq.ResStoryRewarde
#storyActivityReceiveAllFinishReward*.lq.ReqStoryActivityReceiveAllFinishReward.lq.ResStoryReward}
#storyActivityUnlockEndingAndReceive*.lq.ReqStoryActivityUnlockEndingAndReceive*.lq.ResStoryActivityUnlockEndingAndReceiveG
fetchActivityRank.lq.ReqFetchActivityRank.lq.ResFetchActivityRank<
setVerifiedHidden.lq.ReqSetVerifiedHidden.lq.ResCommonV
fetchQuestionnaireList.lq.ReqFetchQuestionnaireList.lq.ResFetchQuestionnaireList\
fetchQuestionnaireDetail.lq.ReqFetchQuestionnaireDetail.lq.ResFetchQuestionnaireDetail@
submitQuestionnaire.lq.ReqSubmitQuestionnaire.lq.ResCommonN
setFriendRoomRandomBotChar!.lq.ReqSetFriendRoomRandomBotChar.lq.ResCommon_
fetchAccountGameHuRecords .lq.ReqFetchAccountGameHuRecords .lq.ResFetchAccountGameHuRecordsS
fetchAccountInfoExtra.lq.ReqFetchAccountInfoExtra.lq.ResFetchAccountInfoExtraB
setAccountFavoriteHu.lq.ReqSetAccountFavoriteHu.lq.ResCommonA
fetchSeerReport.lq.ReqFetchSeerReport.lq.ResFetchSeerReportD
createSeerReport.lq.ReqCreateSeerReport.lq.ResCreateSeerReport@
fetchSeerReportList.lq.ReqCommon.lq.ResFetchSeerReportList4
fetchSeerInfo.lq.ReqCommon.lq.ResFetchSeerInfoH
selectChestChooseUpActivity.lq.ReqSelectChestChooseUp.lq.ReqCommon_
generateAnnualReportToken .lq.ReqGenerateAnnualReportToken .lq.ResGenerateAnnualReportTokenD
fetchAnnualReportInfo.lq.ReqCommon.lq.ResFetchAnnualReportInfo2
remarkFriend.lq.ReqRemarkFriend.lq.ResCommonV
simV2ActivityFetchInfo.lq.ReqSimV2ActivityFetchInfo.lq.ResSimV2ActivityFetchInfo\
simV2ActivityStartSeason.lq.ReqSimV2ActivityStartSeason.lq.ResSimV2ActivityStartSeasonJ
simV2ActivityTrain.lq.ReqSimV2ActivityTrain.lq.ResSimV2ActivityTrain\
simV2ActivitySelectEvent.lq.ReqSimV2ActivitySelectEvent.lq.ResSimV2ActivitySelectEventY
simV2ActivityStartMatch.lq.ReqSimV2ActivityStartMatch.lq.ResSimV2ActivityStartMatchS
simV2ActivityEndMatch.lq.ReqSimV2ActivityEndMatch.lq.ResSimV2ActivityEndMatch@
simV2ActivityGiveUp.lq.ReqSimV2ActivityGiveUp.lq.ResCommonH
simV2ActivitySetUpgrade.lq.ReqSimV2ActivitySetUpgrade.lq.ResCommonk
progressRewardActivityReceive$.lq.ReqProgressRewardActivityReceive$.lq.ResProgressRewardActivityReceiveq
fetchProgressRewardActivityInfo&.lq.ReqFetchProgressRewardActivityInfo&.lq.ResFetchProgressRewardActivityInfo2ı
FastTest,
authGame.lq.ReqAuthGame.lq.ResAuthGame,
	enterGame.lq.ReqCommon.lq.ResEnterGame,
syncGame.lq.ReqSyncGame.lq.ResSyncGame.
finishSyncGame.lq.ReqCommon.lq.ResCommon-
terminateGame.lq.ReqCommon.lq.ResCommon5
inputOperation.lq.ReqSelfOperation.lq.ResCommon5
inputChiPengGang.lq.ReqChiPengGang.lq.ResCommon/
confirmNewRound.lq.ReqCommon.lq.ResCommon8
broadcastInGame.lq.ReqBroadcastInGame.lq.ResCommon=
inputGameGMCommand.lq.ReqGMCommandInGaming.lq.ResCommon=
fetchGamePlayerState.lq.ReqCommon.lq.ResGamePlayerState1
checkNetworkDelay.lq.ReqCommon.lq.ResCommon,
clearLeaving.lq.ReqCommon.lq.ResCommon5
voteGameEnd.lq.ReqVoteGameEnd.lq.ResGameEndVote0
authObserve.lq.ReqAuthObserve.lq.ResCommon2
startObserve.lq.ReqCommon.lq.ResStartObserve+
stopObserve.lq.ReqCommon.lq.ResCommon2Õ
RouteG
requestConnection.lq.ReqRequestConnection.lq.ResRequestConnectionJ
requestRouteChange.lq.ReqRequestRouteChange.lq.ResRequestRouteChange/
	heartbeat.lq.ReqHeartbeat.lq.ResHeartbeatbproto3