<template><ol><li v-for="match in matches" :key="String(match)">{{ match }}</li></ol></template><script setup lang="ts">defineProps<{ matches: unknown[] }>()</script>
