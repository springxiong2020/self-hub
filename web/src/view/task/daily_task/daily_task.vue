<template>
  <div>
    <!-- 搜索框 -->
    <div class="gva-search-box">
      <el-form
        ref="elSearchFormRef"
        :inline="true"
        :model="searchInfo"
        class="demo-form-inline"
        @keyup.enter="onSubmit"
      >
        <el-form-item label="任务名称" prop="name">
          <el-input v-model="searchInfo.name" placeholder="任务名称" />
        </el-form-item>

        <el-form-item label="是否启用" prop="isActive">
          <el-select v-model="searchInfo.isActive">
            <el-option label="是" :value="1" />
            <el-option label="否" :value="0" />
          </el-select>
        </el-form-item>

        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit"
            >查询
          </el-button>
          <el-button icon="refresh" @click="onReset">重置</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 表格 -->
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="openDialog()"
          >新增
        </el-button>
        <el-button
          icon="delete"
          :disabled="!multipleSelection.length"
          @click="onDelete"
          type="danger"
        >
          删除
        </el-button>
      </div>

      <el-table
        ref="multipleTable"
        tooltip-effect="dark"
        :data="tableData"
        row-key="id"
        @selection-change="handleSelectionChange"
      >
        <el-table-column align="center" type="selection" width="55" />
        <el-table-column align="center" label="ID" prop="id" width="55" />
        <el-table-column align="center" label="任务名称" prop="name" />
        <el-table-column align="center" label="任务描述" prop="description" >
          <template #default="{ row }">
            <el-text truncated>{{ row.description }}</el-text>
          </template>
        </el-table-column>
        <el-table-column align="center" label="是否启用" prop="isActive">
          <template #default="{ row }">
            <el-tag :type="tagTypeMap[row.isActive]">
              {{ formatBoolean(row.isActive) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column align="center" label="排序值" prop="sort" />
        <el-table-column align="center" label="计量单位" prop="unit">
          <template #default="{ row }">
            <span>{{ row.unit || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column align="center" label="数值范围" prop="minValue">
          <template #default="{ row }">
            <span>{{ formatValueRange(row) }}</span>
          </template>
        </el-table-column>

        <el-table-column align="center" label="操作" fixed="right" width="210">
          <template #default="{ row }">
            <el-button
              type="info"
              icon="InfoFilled"
              link
              @click="getDetails(row)"
            >
              详情
            </el-button>
            <el-button
              type="warning"
              link
              icon="edit"
              @click="updateDailyTaskFunc(row)"
            >
              编辑
            </el-button>
            <el-button type="danger" link icon="delete" @click="deleteRow(row)"
              >删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="gva-pagination">
        <el-pagination
          layout="total, sizes, prev, pager, next, jumper"
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]"
          :total="total"
          @current-change="handleCurrentChange"
          @size-change="handleSizeChange"
        />
      </div>
    </div>

    <!-- 新增 / 编辑 -->
    <el-drawer
      destroy-on-close
      :size="appStore.drawerSize"
      v-model="dialogFormVisible"
      :show-close="false"
      :before-close="closeDialog"
    >
      <template #header>
        <div class="flex justify-between items-center">
          <span class="text-lg">{{ type === 'create' ? '新增' : '编辑' }}</span>
          <div>
            <el-button :loading="btnLoading" type="primary" @click="enterDialog"
              >确 定
            </el-button>
            <el-button @click="closeDialog">取 消</el-button>
          </div>
        </div>
      </template>

      <el-form
        :model="formData"
        label-position="top"
        ref="elFormRef"
        :rules="rule"
        label-width="80px"
      >
        <el-form-item label="任务名称" prop="name">
          <el-input
            v-model="formData.name"
            :clearable="true"
            placeholder="请输入任务名称"
          />
        </el-form-item>
        <el-form-item label="任务描述" prop="description">
          <el-input
            v-model="formData.description"
            :clearable="true"
            placeholder="请输入任务描述"
          />
        </el-form-item>
        <el-form-item label="计量单位" prop="unit">
          <el-input
            v-model="formData.unit"
            :clearable="true"
            maxlength="16"
            placeholder="请输入计量单位，如：次、分钟、公里"
          />
        </el-form-item>
        <el-form-item label="是否启用" prop="isActive">
          <el-switch
            v-model="formData.isActiveBool"
            @change="handleSwitchChange"
          />
        </el-form-item>
        <el-form-item label="排序值" prop="sort">
          <el-input-number
            v-model="formData.sort"
            :min="0"
            :precision="0"
            placeholder="排序值"
          />
        </el-form-item>
        <el-form-item label="计数值最小值" prop="minValue">
          <el-input-number
            v-model="formData.minValue"
            placeholder="最小值"
            :min="1"
            :precision="0"
          />
        </el-form-item>
        <el-form-item label="计数值最大值" prop="maxValue">
          <el-input-number
            v-model="formData.maxValue"
            :min="1"
            :precision="0"
            placeholder="最大值"
          />
        </el-form-item>
      </el-form>
    </el-drawer>

    <!-- 详情 -->
    <el-drawer
      destroy-on-close
      :size="appStore.drawerSize"
      v-model="detailShow"
      :show-close="true"
      :before-close="closeDetailShow"
      title="详情"
    >
      <el-descriptions :column="1" border>
        <el-descriptions-item label="ID">
          {{ detailForm.id }}
        </el-descriptions-item>
        <el-descriptions-item label="任务名称">
          {{ detailForm.name }}
        </el-descriptions-item>
        <el-descriptions-item label="任务描述">
          {{ detailForm.description }}
        </el-descriptions-item>
        <el-descriptions-item label="是否启用">
          <el-tag :type="tagTypeMap[detailForm.isActive]">
            {{ formatBoolean(detailForm.isActive) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="排序值">
          {{ detailForm.sort }}
        </el-descriptions-item>
        <el-descriptions-item label="计量单位">
          {{ detailForm.unit || '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="数值范围">
          <span>{{ formatValueRange(detailForm) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">
          {{ formatDate(detailForm.createdAt) }}
        </el-descriptions-item>
        <el-descriptions-item label="更新时间">
          {{ formatDate(detailForm.updatedAt) }}
        </el-descriptions-item>
      </el-descriptions>
    </el-drawer>
  </div>
</template>

<script setup>
  import {
    createDailyTask,
    deleteDailyTask,
    deleteDailyTaskByIds,
    updateDailyTask,
    findDailyTask,
    getDailyTaskList
  } from '@/api/task/daily_task'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { ref, reactive } from 'vue'
  import { useAppStore } from '@/pinia'
  import { formatBoolean, formatDate } from '@/utils/format'

  defineOptions({
    name: 'DailyTask'
  })

  // 提交按钮
  const btnLoading = ref(false)
  const appStore = useAppStore()

  // 自动化生成的字典（可能为空）以及字段
  const formData = ref({
    name: '',
    description: '',
    unit: '',
    isActive: 1,
    sort: 1,
    minValue: 1,
    maxValue: 100,
    isActiveBool: true
  })

  // 验证规则
  const rule = reactive({
    name: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      },
      {
        whitespace: true,
        message: '不能只输入空格',
        trigger: ['input', 'blur']
      }
    ],
    description: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      },
      {
        whitespace: true,
        message: '不能只输入空格',
        trigger: ['input', 'blur']
      }
    ],
    isActive: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      }
    ],
    sort: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      }
    ],
    minValue: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      }
    ],
    maxValue: [
      {
        required: true,
        message: '',
        trigger: ['input', 'blur']
      }
    ]
  })

  const elFormRef = ref()
  const elSearchFormRef = ref()

  // =========== 表格控制部分 ===========
  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const searchInfo = ref({
    name: undefined,
    isActive: undefined
  })
  // 重置
  const onReset = () => {
    searchInfo.value = {
      name: undefined,
      isActive: undefined
    }
    getTableData()
  }

  // 搜索
  const onSubmit = () => {
    elSearchFormRef.value?.validate(async (valid) => {
      if (!valid) return
      page.value = 1
      await getTableData()
    })
  }

  // 分页
  const handleSizeChange = (val) => {
    pageSize.value = val
    getTableData()
  }

  // 修改页面容量
  const handleCurrentChange = (val) => {
    page.value = val
    getTableData()
  }

  // 查询
  const getTableData = async () => {
    const table = await getDailyTaskList({
      page: page.value,
      pageSize: pageSize.value,
      ...searchInfo.value
    })
    if (table.code === 0) {
      tableData.value = table.data.list
      total.value = table.data.total
      page.value = table.data.page
      pageSize.value = table.data.pageSize
    }
  }

  getTableData()

  // ============== 表格控制部分结束 ===============

  // 获取需要的字典 可能为空 按需保留
  const setOptions = async () => {}

  // 获取需要的字典 可能为空 按需保留
  setOptions()

  // 多选数据
  const multipleSelection = ref([])
  // 多选
  const handleSelectionChange = (val) => {
    multipleSelection.value = val
  }

  // 删除行
  const deleteRow = (row) => {
    const tip = `确定要删除『${row.name}』吗？`
    ElMessageBox.confirm(tip, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      deleteDailyTaskFunc(row)
    })
  }

  // 多选删除
  const onDelete = async () => {
    ElMessageBox.confirm('确定要删除吗?', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(async () => {
      const ids = []
      if (multipleSelection.value.length === 0) {
        ElMessage({
          type: 'warning',
          message: '请选择要删除的数据'
        })
        return
      }
      multipleSelection.value &&
        multipleSelection.value.map((item) => {
          ids.push(item.id)
        })
      const res = await deleteDailyTaskByIds({ ids })
      if (res.code === 0) {
        ElMessage({
          type: 'success',
          message: '删除成功'
        })
        if (tableData.value.length === ids.length && page.value > 1) {
          page.value--
        }
        await getTableData()
      }
    })
  }

  // 行为控制标记（弹窗内部需要增还是改）
  const type = ref('')

  // 更新行
  const updateDailyTaskFunc = async (row) => {
    const res = await findDailyTask({ id: row.id })
    type.value = 'update'
    if (res.code === 0) {
      formData.value = res.data
      formData.value.isActiveBool = formData.value.isActive === 1
      dialogFormVisible.value = true
    }
  }

  // 删除行
  const deleteDailyTaskFunc = async (row) => {
    const res = await deleteDailyTask({ id: row.id })
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: '删除成功'
      })
      if (tableData.value.length === 1 && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  // 弹窗控制标记
  const dialogFormVisible = ref(false)

  // 打开弹窗
  const openDialog = () => {
    type.value = 'create'
    formData.value.sort = total.value + 1
    dialogFormVisible.value = true
  }

  // 关闭弹窗
  const closeDialog = () => {
    dialogFormVisible.value = false
    formData.value = {
      name: '',
      description: '',
      unit: '',
      isActive: 1,
      sort: 1,
      minValue: 1,
      maxValue: 100,
      isActiveBool: true
    }
  }
  // 弹窗确定
  const enterDialog = async () => {
    btnLoading.value = true
    elFormRef.value?.validate(async (valid) => {
      if (!valid) return (btnLoading.value = false)
      let res
      switch (type.value) {
        case 'create':
          res = await createDailyTask(formData.value)
          break
        case 'update':
          res = await updateDailyTask(formData.value)
          break
        default:
          res = await createDailyTask(formData.value)
          break
      }
      btnLoading.value = false
      if (res.code === 0) {
        ElMessage({
          type: 'success',
          message: '创建/更改成功'
        })
        closeDialog()
        await getTableData()
      }
    })
  }

  const detailForm = ref({})

  // 查看详情控制标记
  const detailShow = ref(false)

  // 打开详情弹窗
  const openDetailShow = () => {
    detailShow.value = true
  }

  // 打开详情
  const getDetails = async (row) => {
    // 打开弹窗
    const res = await findDailyTask({ id: row.id })
    if (res.code === 0) {
      detailForm.value = res.data
      openDetailShow()
    }
  }

  // 关闭详情弹窗
  const closeDetailShow = () => {
    detailShow.value = false
    detailForm.value = {}
  }

  /********************************************************************************************************************/

  // 是否启用
  const tagTypeMap = {
    0: 'danger',
    1: 'success'
  }
  const handleSwitchChange = (value) => {
    formData.value.isActive = value ? 1 : 0
  }

  // 数值范围
  const formatValueRange = ({ minValue, maxValue }) => {
    return `[${minValue},${maxValue}]`
  }
</script>
