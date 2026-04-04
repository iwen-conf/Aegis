<script setup lang="ts">
import { computed } from 'vue'
import { ElIcon } from 'element-plus'
import {
  ArrowRight,
  CircleCheck,
  Connection,
  Clock,
  DataAnalysis,
  Document,
  EditPen,
  Grid,
  Histogram,
  House,
  Reading,
  Refresh,
  Search,
  Setting,
  Tickets,
  UploadFilled,
  WarningFilled,
} from '@element-plus/icons-vue'

type IconName =
  | 'refresh'
  | 'search'
  | 'arrow-right'
  | 'edit-pen'
  | 'upload'
  | 'clock'
  | 'connection'
  | 'data-line'
  | 'finished'
  | 'histogram'
  | 'reading'
  | 'tickets'
  | 'warn-triangle'
  | 'house'
  | 'document'
  | 'grid'
  | 'setting'

const props = defineProps<{
  name: IconName
}>()

const iconComponent = computed(() => {
  switch (props.name) {
    case 'refresh':
      return Refresh
    case 'search':
      return Search
    case 'arrow-right':
      return ArrowRight
    case 'edit-pen':
      return EditPen
    case 'upload':
      return UploadFilled
    case 'clock':
      return Clock
    case 'connection':
      return Connection
    case 'data-line':
      return DataAnalysis
    case 'finished':
      return CircleCheck
    case 'histogram':
      return Histogram
    case 'reading':
      return Reading
    case 'tickets':
      return Tickets
    case 'warn-triangle':
      return WarningFilled
    case 'house':
      return House
    case 'document':
      return Document
    case 'grid':
      return Grid
    case 'setting':
      return Setting
    default:
      return WarningFilled
  }
})
</script>

<template>
  <ElIcon>
    <component :is="iconComponent" />
  </ElIcon>
</template>
