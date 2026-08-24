export function useTimezone(zone = 'Asia/Shanghai') { return (value: string) => new Intl.DateTimeFormat('zh-CN', { timeZone: zone, dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) }
