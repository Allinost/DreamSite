{
  "schemaVersion": 1,
  "orderNo": "{{ORDER_NO}}",
  "status": "draft",
  "customer": {
    "displayName": "",
    "contact": ""
  },
  "site": {
    "slug": "{{SITE_SLUG}}",
    "name": "{{SITE_NAME}}",
    "domain": "",
    "locale": "zh-CN",
    "timezone": "Asia/Shanghai"
  },
  "plan": "standard",
  "modules": {{MODULES_JSON}},
  "features": {
    "guestAccess": false,
    "push": false,
    "analytics": true
  },
  "ai": {
    "provider": "site-default",
    "byok": false,
    "monthlyTokenCap": 3000000
  },
  "contentRating": "all-ages",
  "ip": {
    "nonOfficialDisclaimer": true,
    "licenseConfirmed": false,
    "takedownContact": ""
  },
  "dates": {
    "createdAt": "{{DATE}}",
    "dueAt": "",
    "deliveredAt": null
  },
  "delivery": {
    "mode": "hosted",
    "region": "us",
    "backup": "daily",
    "maintenanceUntil": ""
  }
}
