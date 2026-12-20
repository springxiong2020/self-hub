package task

import (
	"github.com/springbear2020/self-hub/server/constants"
	"github.com/springbear2020/self-hub/server/global"
	"github.com/springbear2020/self-hub/server/model/task"
	"github.com/springbear2020/self-hub/server/model/task/request"
	"gorm.io/gorm"
)

type DailyTaskService struct{}

var dailyTaskCompletionService = new(DailyTaskCompletionService)

func (dailyTaskService *DailyTaskService) CreateDailyTask(uid uint, dailyTask *task.DailyTask) (err error) {
	dailyTask.UserId = uid
	err = global.GVA_DB.Create(dailyTask).Error
	return err
}

func (dailyTaskService *DailyTaskService) DeleteDailyTask(uid uint, id string) (err error) {
	return dailyTaskService.DeleteDailyTaskByIds(uid, []string{id})
}

func (dailyTaskService *DailyTaskService) DeleteDailyTaskByIds(uid uint, ids []string) (err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		// 删除任务时删除任务完成情况
		iErr := tx.Delete(&task.DailyTask{}, "user_id = ? AND id IN ?", uid, ids).Error
		if iErr != nil {
			return iErr
		}
		return tx.Delete(&task.DailyTaskCompletion{}, "user_id = ? AND task_id IN ?", uid, ids).Error
	})
	return err
}

func (dailyTaskService *DailyTaskService) UpdateDailyTask(uid uint, dailyTask task.DailyTask) (err error) {
	err = global.GVA_DB.Model(&task.DailyTask{}).Where("user_id = ? AND id = ?", uid, dailyTask.Id).Updates(&dailyTask).Error
	return err
}

func (dailyTaskService *DailyTaskService) GetDailyTask(uid uint, id string) (dailyTask task.DailyTask, err error) {
	err = global.GVA_DB.Where("user_id = ? AND id = ?", uid, id).First(&dailyTask).Error
	return
}

func (dailyTaskService *DailyTaskService) GetDailyTaskInfoList(uid uint, info request.DailyTaskSearch) (list []task.DailyTask, total int64, err error) {
	// 查询条件
	db := global.GVA_DB.Model(&task.DailyTask{}).Where("user_id = ?", uid)
	if info.Name != nil && *info.Name != "" {
		db = db.Where("name LIKE ?", "%"+*info.Name+"%")
	}
	if info.IsActive != nil {
		db = db.Where("is_active = ?", *info.IsActive)
	}

	// 记录总数
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	// 分页条件
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	// 查询记录
	var dailyTasks []task.DailyTask
	err = db.Order("`sort` desc, id desc").Find(&dailyTasks).Error
	return dailyTasks, total, err
}

func (dailyTaskService *DailyTaskService) ListUncompletedActiveTaskList(uid uint, finishDate string) (list []task.DailyTask, err error) {
	completedTaskIds := global.GVA_DB.Model(&task.DailyTaskCompletion{}).
		Select("task_id").
		Where("user_id = ? AND finish_date = ?", uid, finishDate)

	err = global.GVA_DB.
		Where("user_id = ? AND is_active = ?", uid, constants.AssertionYes).
		Where("id NOT IN (?)", completedTaskIds).
		Order("`sort` desc, id desc").
		Find(&list).Error
	return
}

func (dailyTaskService *DailyTaskService) ListActiveTaskList(uid uint) (list []task.DailyTask, err error) {
	err = global.GVA_DB.Where("user_id = ? AND is_active = ?", uid, constants.AssertionYes).Order("`sort` desc, id desc").Find(&list).Error
	if err != nil {
		return
	}

	// 查询每个任务今日完成情况
	taskIds := make([]int, len(list))
	for i, item := range list {
		taskIds[i] = *item.Id
	}
	completedTasks, err := dailyTaskCompletionService.ListTodayCompletedTasks(uid, taskIds)
	if err != nil {
		return nil, err
	}

	// 设置已完成任务状态
	for _, ct := range completedTasks {
		for i, item := range list {
			if *item.Id == *ct.TaskId {
				list[i].Completed = true
			}
		}
	}

	return
}
