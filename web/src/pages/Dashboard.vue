<template><main><h1>时间银行</h1><p>技能互助、预约履约和时间币结算</p><section><h2>今日任务</h2><ul><li v-for="task in tasks" :key="task.id">{{ task.title }} · {{ task.status }}</li></ul></section></main></template>
<script setup lang="ts">import { ref } from 'vue'; const tasks = ref([{id:'demo-1',title:'陪伴社区花园',status:'待确认'}])</script>
