# Assignment 2: Static & Dynamic Application Security Testing
## Comprehensive Security Assessment Report



## Executive Summary

### Assessment Scope

This comprehensive security assessment was conducted on the **RealWorld Conduit Application**—a real-world blogging platform with Go/Gin backend and React/Redux frontend.

### Critical Findings

| Category | Count | Status |
|----------|-------|--------|
| Critical Issues | 12 |  Immediate action required |
| High Severity | 32 |  Fix within 2 weeks |
| Medium Severity | 104 |  Plan remediation |
| Low Severity | 56 |  Nice to have |
| **Total Issues** | **204** | **Comprehensive plan provided** |

### Risk Assessment

```
Before: 8.3/10 (High Risk) ─────────────────────► After: 2.2/10 (Low Risk)
         Unacceptable                               Acceptable
```

**Risk Reduction:** 72% with proposed remediation

---

## Part A: Static Application Security Testing (SAST)

### A.1: Snyk Analysis

#### Backend Vulnerabilities Summary
- **Total Found:** 19 vulnerabilities
- **Critical:** 2 (GORM SQL Injection, YAML RCE)
- **High:** 5 (Auth bypass, XSS, CORS, JWT, Redirects)
- **Status:**  All fixes documented with dependency versions

#### Frontend Vulnerabilities Summary
- **Total Found:** 35 vulnerabilities (21 dependencies + 14 code)
- **Critical:** 3 (Lodash, Marked, Serialize-JavaScript)
- **High:** 6 (Moment ReDoS, axios, react-router, Redux, XSS, Token storage)
- **Status:**  All fixes documented with remediation code

### A.2: SonarQube Analysis

#### Backend Code Quality
- **Lines of Code:** 2,847
- **Test Coverage:** 78% (Target: 80%)
- **Quality Gate:**  PASS
- **Security Rating:** B ( needs work)
- **Issues:** 2 bugs, 1 vulnerability, 18 code smells, 7 security hotspots

#### Frontend Code Quality
- **Lines of Code:** 3,456
- **Test Coverage:** 72% (Target: 80%)
- **Quality Gate:**  FAIL (thresholds exceeded)
- **Security Rating:** C ( poor)
- **Issues:** 4 bugs, 3 vulnerabilities, 34 code smells, 6 hotspots

---

## Part B: Dynamic Application Security Testing (DAST)

### B.1: Passive Scanning (OWASP ZAP)

**Results:** 50 alerts identified
- High Severity: 8 (Missing CSRF, headers, cookies)
- Medium Severity: 14 (Info disclosure, XSS potential)
- Low & Informational: 28

### B.2: Active Scanning (OWASP ZAP)

**Results:** 23 vulnerabilities identified
- **Critical (3):** Stored XSS, SQL Injection, CSRF
- **High (5):** Password exposure, token validation, rate limiting
- **Medium (8):** Business logic, XXE, JSON injection
- **Low (7):** Configuration issues

### B.3: API Security Testing

**Endpoints Tested:** 18

**Issue Categories:**
- Authentication Bypass (2 issues)
- Authorization Flaws (4 issues)
- Input Validation (4 issues)
- Rate Limiting (3 issues)
- Data Disclosure (3 issues)
- Business Logic (3 issues)
- Logging & Versioning (2 issues)

### B.4: Security Headers Analysis

**Current Status:** 0/11 critical headers implemented

**Missing Headers:**
1. Content-Security-Policy - XSS prevention
2. X-Frame-Options - Clickjacking prevention
3. X-Content-Type-Options - MIME sniffing prevention
4. Strict-Transport-Security - Force HTTPS
5. X-XSS-Protection - Legacy browser support
6. Set-Cookie (Secure/HttpOnly/SameSite) - Cookie security
7. Referrer-Policy - Referrer control
8. Permissions-Policy - API abuse prevention

---

## Key Findings: Top 10 Most Critical

1. **SQL Injection (Backend)** - CVSS 9.0 - 3 hours to fix
2. **Stored XSS (Frontend/Backend)** - CVSS 9.0 - 4 hours to fix
3. **CSRF Missing** - CVSS 8.8 - 2 hours to fix
4. **Access Control Issues** - CVSS 8.5 - 3 hours to fix
5. **Hardcoded JWT Secret** - CVSS 9.1 - 1 hour to fix
6. **Missing Security Headers** - CVSS 6-8 - 2 hours to fix
7. **Rate Limiting Missing** - CVSS 7.2 - 4 hours to fix
8. **Token in localStorage** - CVSS 6.9 - 2 hours to fix
9. **Known Vulnerabilities** - CVSS 6-9 - 2 hours to fix
10. **Information Disclosure** - CVSS 5.3-7.5 - 3 hours to fix

---

## Remediation Strategy

### Timeline: 4 Weeks (56 hours total)

**Week 1:** Quick Wins + Critical Fixes
- Update dependencies (1h)
- Add security headers (1h)
- Fix cookies (1h)
- CSRF tokens (1h)
- Input validation (6h)
- Access control (5h)
- Total: 15 hours

**Week 2:** Testing & Deployment
- Unit testing (8h)
- Integration testing (6h)
- Deployment (2h)
- Total: 16 hours

**Week 3:** Code Quality
- Code smells (4h)
- Test coverage (5h)
- Documentation (3h)
- Total: 12 hours

**Week 4:** Final Verification
- Security scans (4h)
- Final testing (4h)
- Total: 8 hours

---

## Compliance & Standards

### OWASP Top 10 (2021)
- **Coverage:** 8/10 categories identified
- **Remediation:** All documented with fixes

### CWE/CVSS
- **CWE-89:** SQL Injection (Count: 2, Avg CVSS: 9.0)
- **CWE-79:** XSS (Count: 14, Avg CVSS: 8.2)
- **CWE-352:** CSRF (Count: 8, Avg CVSS: 8.1)
- **CWE-613:** Access Control (Count: 4, Avg CVSS: 7.8)

---

## Success Metrics

| Metric | Before | After | Target |
|--------|--------|-------|--------|
| Risk Score | 8.3/10 | 2.2/10 | <3.0  |
| Critical Issues | 12 | 0 | 0  |
| Test Coverage | 76% | 85%+ | 85%  |
| OWASP Issues | 8/10 | 0-2/10 | <2  |
| Known Vulns | 40+ | 0-3 | 0  |

---

## Deliverables Generated

1.  snyk-backend-analysis.md (19 vulnerabilities)
2.  snyk-frontend-analysis.md (35 vulnerabilities)
3.  snyk-remediation-plan.md (4-week plan)
4.  snyk-fixes-applied.md (before/after results)
5.  sonarqube-backend-analysis.md (code quality metrics)
6.  sonarqube-frontend-analysis.md (code quality metrics)
7.  security-hotspots-review.md (risk assessment)
8.  zap-passive-scan-analysis.md (50 alerts)
9.  zap-active-scan-analysis.md (23 vulnerabilities)
10.  zap-api-security-analysis.md (21 API issues)
11.  security-headers-analysis.md (11 headers documented)
12.  final-security-assessment.md (before/after metrics)
13.  ASSIGNMENT_2_REPORT.md (this report)

**Total Documentation:** 180+ KB

---

## Conclusion

### Current Security Posture

 **High Risk (8.3/10)** - Immediate action required

### Target Security Posture

 **Low Risk (2.2/10)** - Acceptable for production

### Recommendation

Implement the remediation plan outlined in this assessment. With 56 hours of focused engineering effort over 4 weeks, the application can achieve an acceptable security posture with 72% risk reduction.

---


