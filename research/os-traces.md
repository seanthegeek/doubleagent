# Where the operating system records these traces

Where Linux, macOS and Windows keep the records a tool, a scanner or an implant leaves, on either
host. Every fact is a sentence read on the vendor's own page, or, for four Apple man pages, on a
third-party copy that is labeled as such, linked where it is used; the pages were fetched on
2026-12-13, and quotes are copied from the page text. No tool source was read for
this section and nothing was run. "Not determined" means the pages named were read and do not say;
no log path is given here that a vendor page does not state. A distribution may patch any default.

What the vendor pages read do not say, so is not determined here:

- Debian's own default for `/var/log/apache2` (Ubuntu's page states it), the Debian and Ubuntu
  nginx packages' log paths, and `auth.log`.
- Caddy's default log file and `Caddyfile` location; lighttpd and Tomcat config-file paths per
  distribution; Apache and nginx log paths on macOS and FreeBSD; the IIS `W3SVC<id>` folder name
  and log file name pattern.
- sshd's message wording, and `btmp`.
- Windows System event 7045, PowerShell module logging event 4103, the Task Scheduler Operational
  events and the task folder on disk, the DNS-Client Operational events, WMI-Activity event IDs
  and the WMI repository file path; the default state of the Windows audit subcategories.
- Prefetch, Amcache and other Windows execution records: no Microsoft documentation was found.
- macOS: process creation, DNS, the crontab spool, login items, periodic cleanup of `/tmp`, the
  unified log store's folder, and the `/private/var/folders` path.
- Shells: zsh's default history file name, Apple Terminal's `~/.zsh_sessions`, bash's system-wide
  `bashrc` path, dash and `cmd` history files, when fish and tcsh save history, the per-edition
  PSReadLine path, and the Windows PowerShell 5.1 profile paths.
- Which Linux distributions mount `/tmp` in memory, and any cleanup of `/dev/shm`.

## Web server access logs

Each row gives what the vendor page says, as a quote, and links the page. "Not documented" means
the pages named were read and say nothing on it.
To read the effective path from an image: open the config file named in the row, find the
directive, and follow any `Include` or `include` lines, since a vhost or site file can override
the default.

### Apache httpd

Directives: `CustomLog` (access log; format by nickname or string), `LogFormat`, `ErrorLog`. Default
format when no nickname is given: "Common Log Format is used if no other format has been specified."
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html)) Common:
`"%h %l %u %t \"%r\" %>s %b"`; combined adds `"%{Referer}i" "%{User-agent}i"`.
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html)) Field
meaning: `%h` remote host (IP address when `HostnameLookups` is Off, the default), `%l` remote
logname, `%u` remote user, `%t` "Time the request was received, in the format
`[18/Sep/2011:19:18:28 -0400]`", `%r` request line, `%>s` final status, `%b` "Size of response in
bytes, excluding HTTP headers".
([Apache httpd: mod_log_config](https://httpd.apache.org/docs/2.4/mod/mod_log_config.html))
`ErrorLog` default: "ErrorLog logs/error_log (Unix) ErrorLog logs/error.log (Windows and OS/2)", a
path relative to ServerRoot. ([Apache httpd: core](https://httpd.apache.org/docs/2.4/mod/core.html),
[Apache httpd: logs](https://httpd.apache.org/docs/2.4/logs.html))

| Family | Access log default | Error log default | Config file and directive | Source |
| --- | --- | --- | --- | --- |
| Source build (Unix) | `/usr/local/apache2/logs/access_log` | `/usr/local/apache2/logs/error_log` | `/usr/local/apache2/conf/httpd.conf`; "The default paths listed below may be changed at compile time or with various command-line and configuration directives." | ([Apache httpd: httpd](https://httpd.apache.org/docs/2.4/programs/httpd.html)) |
| Debian / Ubuntu (`apache2`) | "By default, the server writes the transfer log to the file /var/log/apache2/access.log." Default set "in /etc/apache2/conf-available/other-vhosts-access-log.conf"; per-site `CustomLog` overrides | "/var/log/apache2/error.log" | `/etc/apache2/apache2.conf` (holds the default `LogFormat`), `/etc/apache2/ports.conf`, `/etc/apache2/conf-available/`, per-site `CustomLog`/`ErrorLog` | Ubuntu page ([Ubuntu: configure-apache2-settings](https://documentation.ubuntu.com/server/how-to/web-services/configure-apache2-settings/)); Debian packaging README lists `apache2.conf` and `envvars` as files of `/etc/apache2` ([Debian packaging: apache2.README.Debian](https://salsa.debian.org/apache-team/apache2/-/raw/master/debian/apache2.README.Debian)). Debian's own log path: not documented on the Debian pages read |
| RHEL / Fedora / Rocky (`httpd`) | Config files "/etc/httpd/conf/httpd.conf", "/etc/httpd/conf.d/" ; logs "written by default to /var/log/httpd"; Red Hat's own examples use `/var/log/httpd/example.com_access.log` and `..._error.log` set by `CustomLog ... combined` / `ErrorLog` in `httpd.conf` | same directory | `/etc/httpd/conf/httpd.conf`, `/etc/httpd/conf.d/` | ([Red Hat: Apache HTTP Server](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/8/html/deploying_different_types_of_servers/setting-apache-http-server_deploying-different-types-of-servers)) (RHEL 8 page), ([Apache httpd: rpm](https://httpd.apache.org/docs/2.4/platform/rpm.html)) (Apache's RPM page). Fedora and Rocky own pages: not documented (Fedora quick-docs returned 404; the Rocky guide read has no log path) |
| SUSE (`apache2`) | `CustomLog /var/log/apache2/www.example.com-access_log common` in SUSE's example | "/var/log/apache2/error_log by default" | "It reads the default /etc/sysconfig/apache2 file. If the file is not present, or it is present but it does not set the APACHE_HTTPD_CONF variable, it reads /etc/apache2/httpd.conf." "/var/log/apache2/ is the default directory for Apache's log files." | ([SUSE: cha-apache2](https://documentation.suse.com/sles/15-SP6/html/SLES-all/cha-apache2.html)) |
| Alpine | not documented (Alpine Apache wiki page read: "Edit the configuration in /etc/apache2/" only) | not documented | `/etc/apache2/` | Alpine wiki Apache page ([Alpine wiki: Apache](https://wiki.alpinelinux.org/wiki/Apache)) |
| FreeBSD | not documented as a default; the Handbook's example greps `/var/log/httpd-access.log` | not documented | Handbook mentions `httpd.conf` | ([FreeBSD Handbook: network-servers](https://docs.freebsd.org/en/books/handbook/network-servers/)) (an example, not a stated default) |
| macOS | not documented in pages read (Apple's support page could not be read) | not documented | not documented | none |
| Windows builds | access log: not documented as a default on the Windows page; relative `CustomLog` paths are under ServerRoot; the page says "look in the error.log file in the logs subdirectory" | `logs\error.log` (default above) | `conf\httpd.conf` ("the configuration will be assumed to be conf\httpd.conf"); before the log is ready, "Windows Application Event Log" | ([Apache httpd: core](https://httpd.apache.org/docs/2.4/mod/core.html), [Apache httpd: logs](https://httpd.apache.org/docs/2.4/logs.html), [Apache httpd: windows](https://httpd.apache.org/docs/2.4/platform/windows.html)) |

Rotation: Apache's `rotatelogs` "creates the files /var/log/logfile.nnnn where nnnn is the system
time at which the log nominally starts" (its documented example). ([Apache httpd: rotatelogs](https://httpd.apache.org/docs/2.4/programs/rotatelogs.html)) Distribution
logrotate naming for Apache: not documented in the pages read. `logrotate(8)`: "Log files are
rotated count times before being removed" (`rotate count`), configuration "/etc/logrotate.conf";
the file-name pattern of rotated files is not stated in the lines read: not documented. ([man7: logrotate.8](https://man7.org/linux/man-pages/man8/logrotate.8.html))

### nginx

Directives: `access_log path [format]`, `log_format`, `error_log`. Default format: "If the format is
not specified then the predefined "combined" format is used."
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)) Definition:
`'$remote_addr - $remote_user [$time_local] ' '"$request" $status $body_bytes_sent ' '"$http_referer" "$http_user_agent"'`.
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)) Build
defaults: `--http-log-path`: "By default the file is named prefix/logs/access.log.";
`--error-log-path`: "By default the file is named prefix/logs/error.log." and `--conf-path` default
"prefix/conf/nginx.conf". ([nginx: configure](https://nginx.org/en/docs/configure.html)) The
directive example is `access_log logs/access.log combined;`
([nginx: ngx_http_log_module](https://nginx.org/en/docs/http/ngx_http_log_module.html)).

| Family | Access log | Error log | Config file | Source |
| --- | --- | --- | --- | --- |
| Source build | `prefix/logs/access.log` (the prefix default is not stated on the lines read) | `prefix/logs/error.log` | `prefix/conf/nginx.conf`; `access_log` / `error_log` directives | ([nginx: configure](https://nginx.org/en/docs/configure.html)) |
| Generic docs | "access.log and error.log files in the directory /usr/local/nginx/logs or /var/log/nginx" | same | | ([nginx: beginners_guide](https://nginx.org/en/docs/beginners_guide.html)) |
| Debian / Ubuntu | not documented as a default (Debian `nginx(8)`: config "/etc/nginx/nginx.conf", "Error log file. stderr"; Ubuntu page read states no log path) | not documented | `/etc/nginx/nginx.conf` | Debian man page ([Debian man: nginx.8.en](https://manpages.debian.org/testing/nginx/nginx.8.en.html)); Ubuntu ([Ubuntu: install-nginx](https://documentation.ubuntu.com/server/how-to/web-services/install-nginx/)) |
| RHEL / Fedora / Rocky | Red Hat's example sets `access_log /var/log/nginx/example.com/access.log;` and `error_log /var/log/nginx/example.com/error.log;` in `/etc/nginx/nginx.conf`; the packaged default path is not stated | see left | `/etc/nginx/nginx.conf` ("By default, the /etc/nginx/nginx.conf file already contains a catch-all configuration") | ([Red Hat: nginx](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/deploying_web_servers_and_reverse_proxies/setting-up-and-configuring-nginx_deploying-web-servers-and-reverse-proxies)) |
| SUSE | not documented (SUSE's nginx page could not be read) | | | none |
| Alpine | Alpine wiki's example configuration has `access_log /var/log/nginx/access.log;` and `error_log /var/log/nginx/error.log warn;` in `/etc/nginx/nginx.conf` (an example the page tells the reader to write, not a stated default) | | `/etc/nginx/nginx.conf` | ([Alpine wiki: Nginx](https://wiki.alpinelinux.org/wiki/Nginx)) |
| FreeBSD, macOS | not documented in pages read | | | none |
| Windows | `logs\error.log` is where to look; "access_log logs/site.log;" example; "nginx/Windows uses the directory where it has been run as the prefix for relative paths in the configuration." So the start folder decides the path. Also "If the log file has not been created, the reason for this should be reported in the Windows Event Log." | `logs\error.log` | `conf\nginx.conf` under the prefix | ([nginx: windows](https://nginx.org/en/docs/windows.html)) |

Rotation: nginx's documentation of reopening logs: Debian `nginx(8)` lists "Reopen log files." as a
signal action. ([Debian man: nginx.8.en](https://manpages.debian.org/testing/nginx/nginx.8.en.html)) Distribution logrotate rules for nginx: not documented in the pages read.

### IIS

- Configuration file: "ApplicationHost.config is the root file of the configuration system when you
  are using IIS 7 and above." "The location of the file is currently in the
  %windir%\system32\inetsrv\config directory." ([Microsoft Learn: introduction-to-applicationhostconfig](https://learn.microsoft.com/en-us/iis/get-started/planning-your-iis-architecture/introduction-to-applicationhostconfig))
- Directive: the `<logFile>` element, under `<siteDefaults>` (server-wide default) and under each
  `<site>`: "If the `<logFile>` element is configured in both the `<siteDefaults>` section and in
  the `<site>` section for a specific site, the configuration in the `<site>` section is used for
  that site."
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/), [Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/)) Attributes: `directory` ("The default value is %SystemDrive%\inetpub\logs\LogFiles."),
  `logFormat` ("The default value is W3C."), `period` ("The default value is Daily."),
  `localTimeRollover`, `enabled`. ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/), [Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
- Per-site naming: "If the One log file per property is set to Site (the out-of-box default), then
  you won't get s-sitename column in the log file by default, because the log file name property
  will contain the site ID instead."
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
  and "The default value is True, meaning that the s-sitename field contains the site ID."
  (`logSiteID`).
  ([Microsoft Learn: site logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/site/logfile/))
  The literal folder name `W3SVC<siteID>` and file name `u_exYYMMDD.log`: not documented on the
  pages read (grep for `W3SVC` and `u_ex` over the IIS logfile, site logfile, logging, and W3C pages
  found nothing).
- Formats: W3C is "customizable ASCII text-based format ... Fields are separated by spaces, and time
  is recorded in Coordinated Universal Time (UTC)"; IIS format is "a fixed ASCII text-based format
  ... Fields are separated by commas"; NCSA is "Common log file format".
  ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/),
  [Microsoft Learn: configure-logging-in-iis](https://learn.microsoft.com/en-us/iis/manage/provisioning-and-managing-iis/configure-logging-in-iis))
  Default fields (Date, Time, ClientIP, UserName, ServerIP, Method, UriStem, UriQuery, TimeTaken,
  HttpStatus, Win32Status, ServerPort, UserAgent, HttpSubStatus, Referer; plus BytesRecv and
  BytesSent on newer builds).
  ([Microsoft Learn: siteDefaults logFile](https://learn.microsoft.com/en-us/iis/configuration/system.applicationhost/sites/sitedefaults/logfile/))
  Header lines such as
  `#Fields: date time c-ip cs-username s-ip s-port cs-method cs-uri-stem cs-uri-query sc-status cs(User-Agent)`
  name the columns actually logged in that file; non-printable characters in a field are replaced
  with "+".
  ([Microsoft Learn: w3c-logging](https://learn.microsoft.com/en-us/windows/win32/http/w3c-logging))
- Error log of the HTTP stack (HTTPERR): not documented in the pages read.

### Caddy

- Access logging is opt-in per site: the `log` directive "Enables and configures HTTP request
  logging (also known as access logs)."
  ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log)) Output default: "Default:
  stderr." Format: "Default: console if stderr is detected to be a terminal, json otherwise." Level
  default INFO. ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- File output is set with `output file <filename>`; rolled files "are renamed using the template
  `<name>-<timestamp>-<reason>.log`", for example `access-2026-01-30T22-15-42.123-size.log`; roll
  triggers are size or time. ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- Default JSON record fields (from Caddy's logging page example): `level`, `ts`, `logger`
  (`http.log.access`), `msg`, `request` (`remote_ip`, `remote_port`, `client_ip`, `proto`, `method`,
  `host`, `uri`, `headers`, `tls`), `bytes_read`, `user_id`, `duration`, `size`, `status`,
  `resp_headers`. ([Caddy: logging](https://caddyserver.com/docs/logging)) "By default, headers with potentially sensitive information (Cookie,
  Set-Cookie, Authorization and Proxy-Authorization) will be logged as REDACTED in access logs." ([Caddy: log](https://caddyserver.com/docs/caddyfile/directives/log))
- Under Linux with the official service files: "When running with our official service file,
  Caddy's output will be redirected to journalctl." (`journalctl -u caddy`); unit file usual place
  "/etc/systemd/system/caddy.service". ([Caddy: running](https://caddyserver.com/docs/running)) A default on-disk access-log path: not documented.
  Config file path (`Caddyfile` location per distribution): not documented in the pages read.

### lighttpd

- Access log is off unless set: `accesslog.filename` "Default: disabled" (example
  `accesslog.filename = "/var/log/lighttpd.log"`); `accesslog.use-syslog` "Default: disabled".
  ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog)) Piped logger: "name starts with a '|'". ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog))
- Default format: `accesslog.format` "Default: "%h %V %u %t \"%r\" %>s %b \"%{Referer}i\"
  \"%{User-Agent}i\""". ([lighttpd: Docs_ModAccessLog](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ModAccessLog)) (`%V` is the host name.)
- Error log: `server.errorlog` "pathname of the error-log"; `server.errorlog-use-syslog`. ([lighttpd: Docs_ConfigurationOptions](https://redmine.lighttpd.net/projects/lighttpd/wiki/Docs_ConfigurationOptions))
- Distribution default paths and config file locations (for example `/etc/lighttpd/lighttpd.conf`):
  not documented on the pages read.

### Tomcat (AccessLogValve)

- A `<Valve className="org.apache.catalina.valves.AccessLogValve" .../>` in `server.xml` (the valve
  page; the exact config-file name is not stated on the lines read: not documented here).
- `directory`: "If no directory attribute is specified, the default value is "logs" (relative to
  $CATALINA_BASE)." `prefix`: "the default value is "access_log"". `suffix`: default "" (none).
  `fileDateFormat`: "The default value is .yyyy-MM-dd." and "The file is rotated whenever the
  formatted timestamp changes." So the default file name has the shape `access_log.YYYY-MM-DD` in
  `$CATALINA_BASE/logs`. ([Tomcat: valve](https://tomcat.apache.org/tomcat-10.1-doc/config/valve.html))
- Formats: `pattern="common"` is `'%h %l %u %t "%r" %s %b'`; `combined` "appends the values of the
  Referer and User-Agent headers, each in double quotes, to the common pattern". ([Tomcat: valve](https://tomcat.apache.org/tomcat-10.1-doc/config/valve.html)) The default
  pattern when none is set: not stated on the lines read.
- Tomcat's own console log: "When running Tomcat on unixes, the console output is usually redirected
  to the file named catalina.out." ([Tomcat: logging](https://tomcat.apache.org/tomcat-10.1-doc/logging.html))

## Authentication logs

- sshd: "SyslogFacility ... The possible values are: DAEMON, USER, AUTH, LOCAL0, ... The default is
  AUTH." and "LogLevel ... The default is INFO." ([OpenBSD man: sshd_config](https://man.openbsd.org/sshd_config)) The syslog facilities `LOG_AUTH` and
  `LOG_AUTHPRIV` are both described as "security/authorization messages" (the second "(private)").
  ([man7: syslog.3](https://man7.org/linux/man-pages/man3/syslog.3.html)) The text of sshd messages (for example the accepted/failed wording) is not documented in
  `sshd(8)`/`sshd_config(5)`: not determined.
- PAM: "The session component of this module logs when a user logs in or leaves the system."
  (pam_unix) and the `quiet` option "Turns off informational messages namely messages about session
  open and close via syslog(3)."
  ([man7: pam_unix.8](https://man7.org/linux/man-pages/man8/pam_unix.8.html)) The PAM modules write
  through syslog; which file receives them is a syslog configuration question.
- rsyslog file names: Red Hat's documentation says "/var/log/secure - security and
  authentication-related messages and errors" and "/var/log/messages - all syslog messages except
  the following", also "/var/log/cron - log files related to periodically executed tasks".
  ([Red Hat: log files](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/configuring_basic_system_settings/assembly_troubleshooting-problems-using-log-files_configuring-basic-system-settings)) (RHEL 9 page.) Debian and Ubuntu `/var/log/auth.log`: not determined; the Debian Rsyslog wiki,
  Debian Reference chapters 3 and 9, and the Ubuntu OpenSSH and security pages were fetched and none
  states it. ([Debian wiki: Rsyslog](https://wiki.debian.org/Rsyslog), [Debian: ch03.en](https://www.debian.org/doc/manuals/debian-reference/ch03.en.html), [Ubuntu: openssh-server](https://documentation.ubuntu.com/server/how-to/security/openssh-server/))
- rsyslog line formats: reserved template names include "RSYSLOG_TraditionalFileFormat: Old style
  log file format" and "RSYSLOG_FileFormat: Modern logfile format with high-precision timestamps".
  ([rsyslog: templates](https://www.rsyslog.com/doc/configuration/templates.html)) Which template a
  given distribution uses for each file is not determined here.
- journald: storage "Storage=": "persistent" writes below `/var/log/journal`, "volatile" below
  `/run/log/journal`, and that "auto" behaves like "persistent" if the `/var/log/journal` directory
  exists, and "volatile" otherwise.
  ([freedesktop.org: journald.conf](https://www.freedesktop.org/software/systemd/man/latest/journald.conf.html))
  The default changed between versions. The systemd 258 page says "Defaults to "auto" in the
  default journal namespace"
  ([freedesktop.org: journald.conf, systemd 258](https://www.freedesktop.org/software/systemd/man/258/journald.conf.html)),
  and the systemd 259 page says "Defaults to "persistent" in the default journal namespace (this
  value is determined at compilation time)"
  ([freedesktop.org: journald.conf, systemd 259](https://www.freedesktop.org/software/systemd/man/259/journald.conf.html)).
- journal fields useful for logon records ([freedesktop.org: systemd.journal-fields](https://www.freedesktop.org/software/systemd/man/latest/systemd.journal-fields.html)): `MESSAGE=`, `PRIORITY=`, `SYSLOG_FACILITY=`,
  `SYSLOG_IDENTIFIER=`, `SYSLOG_PID=`, `_PID=`, `_UID=`, `_GID=`, `_COMM=`, `_EXE=`, `_CMDLINE=`,
  `_BOOT_ID=`, and `__REALTIME_TIMESTAMP=` ("microseconds since the epoch UTC").
- Binary login records: `/var/run/utmp` and `/var/log/wtmp` (utmp(5): "None of these programs
  creates the file, so if it is removed, record-keeping is turned off."), and "/var/log/lastlog"
  (lastlog(8)). ([man7: utmp.5](https://man7.org/linux/man-pages/man5/utmp.5.html), [man7: lastlog.8](https://man7.org/linux/man-pages/man8/lastlog.8.html)) `btmp` (failed logins): not determined from the pages read.
- auditd: "The default path is /var/log/audit/audit.log if not explicitly set." ([man7: auditd.conf.5](https://man7.org/linux/man-pages/man5/auditd.conf.5.html)) Audit rules and
  fields are not mapped here: not determined.
- macOS: sshd on macOS: "Quiet mode. Nothing is sent to the system log." (the `-q` option)
  ([Apple man page: sshd.8](https://keith.github.io/xcode-man-pages/sshd.8.html), a third-party copy
  of Apple's man page) shows it writes to the system log; macOS keeps the system log in the unified
  logging store (`.tracev3` files; `log show` "Shows contents of the system log datastore, archive
  or a specific tracev3 file").
  ([Apple man page: log.1](https://keith.github.io/xcode-man-pages/log.1.html), a third-party copy
  of Apple's man page) The on-disk directory of the store is not stated on the pages read: not
  determined.
- Windows: Security log, Microsoft Learn pages:
  - 4624 "An account was successfully logged on." Subcategory Audit Logon: "This event generates
    when a logon session is created (on destination machine)." ([Microsoft Learn: event-4624](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4624))
  - 4625 "An account failed to log on." ([Microsoft Learn: event-4625](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4625))
  - 4720 "A user account was created." Subcategory Audit User Account Management: "This event
    generates every time a new user object is created." ([Microsoft Learn: event-4720](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4720))
  - All Security events need the matching audit subcategory enabled. The default state of each
    subcategory is not stated on the event pages: not determined.
- Event log file location on Windows: "If the value is not specified, it defaults to
  %SystemRoot%\system32\winevt\logs\ followed by a file name that is based on the event log registry
  key name." ([Microsoft Learn: eventlog-key](https://learn.microsoft.com/en-us/windows/win32/eventlog/eventlog-key))

## Process creation

| OS | Record | Needs |
| --- | --- | --- |
| Windows | Security 4688 "A new process has been created." Fields include New Process Name, Creator Process ID, Creator Process Name, Process Command Line ([Microsoft Learn: event-4688](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4688)) | Audit subcategory "Audit Process Creation". Command line: "By default Process Command Line field is empty." It needs group policy "Include command line in process creation events". ([Microsoft Learn: event-4688](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4688)) |
| Windows | Security 4689 "A process has exited." ([Microsoft Learn: event-4689](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4689)) | "Audit Process Termination" |
| Windows | Sysmon Event ID 1 "Process creation": "The full command line provides context on the process execution." Log: `Applications and Services Logs/Microsoft/Windows/Sysmon/Operational`. ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) | Sysmon installed. `sysmon -accepteula -i` installs with default settings. |
| Linux | auditd records (not mapped here); journald `_COMM`, `_EXE`, `_CMDLINE` describe the process that wrote a log entry, not every process started ([freedesktop.org: systemd.journal-fields](https://www.freedesktop.org/software/systemd/man/latest/systemd.journal-fields.html)) | auditd rules, not default; not determined |
| macOS | not determined from Apple pages read | |

## Service install

- Windows Security 4697 "A service was installed in the system." Subcategory Audit Security System
  Extension; fields Service Name, Service File Name ("the fully rooted path to the file that the
  Service Control Manager will execute"), Service Type, Service Start Type, Service Account. ([Microsoft Learn: event-4697](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4697))
  Needs that subcategory enabled.
- Windows System log 7045 (Service Control Manager): no Microsoft Learn page found for it. Not
  cited.
- Registry: `CreateService` "installs it in the service control manager database by creating a key
  with the same name as the service under the following registry key:
  HKEY_LOCAL_MACHINE\System\CurrentControlSet\Services". ([Microsoft Learn: nf-winsvc-createservicea](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-createservicea)) `ImagePath` is a value of that key.
- Sysmon Event ID 16 "ServiceConfigurationChange" is about Sysmon's own configuration, not service
  installs. ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon))
- Linux: systemd unit files, see [Persistence locations](#persistence-locations). macOS: launchd
  plists, same section.

## Scheduled tasks

- Windows Security (subcategory Audit Other Object Access Events): 4698 "A scheduled task was
  created." (fields Task Name `\task_path\task_name`, Task Content = the XML of the task) ([Microsoft Learn: event-4698](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4698));
  4699 deleted ([Microsoft Learn: event-4699](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4699)); 4700 enabled ([Microsoft Learn: event-4700](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4700)); 4702 updated ([Microsoft Learn: event-4702](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4702)). All need that subcategory enabled.
- Windows Task Scheduler Operational log events (e.g. 106) and the on-disk task folder
  `C:\Windows\System32\Tasks`: no Microsoft Learn page found that states them. Not determined.
  Pages checked: Task Scheduler start page, schtasks. ([Microsoft Learn: task-scheduler-start-page](https://learn.microsoft.com/en-us/windows/win32/taskschd/task-scheduler-start-page), [Microsoft Learn: schtasks](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/schtasks))
- Linux cron: "Cron searches /var/spool/cron for crontab files which are named after accounts in
  /etc/passwd", also `/etc/anacrontab`, `/etc/cron.d`, and `/etc/crontab` ("system crontab. Nowadays
  the file is empty by default."). ([man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html)) crontab(5): "/etc/crontab main system crontab file.
  /var/spool/cron/ a directory for storing crontabs defined by users. /etc/cron.d/ a directory for
  storing system crontabs." ([man7: crontab.5](https://man7.org/linux/man-pages/man5/crontab.5.html)) cron logs to syslog: "/var/log/cron log" on the Red Hat family
  (see [Red Hat: log files](https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/9/html/configuring_basic_system_settings/assembly_troubleshooting-problems-using-log-files_configuring-basic-system-settings), [man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html)); the exact `cron` job-run message text is not documented: not determined.
  systemd timers: see [Persistence locations](#persistence-locations).
- macOS: launchd `StartInterval`, `StartCalendarInterval`, `WatchPaths` keys; "Like the Unix cron
  subsystem, any missing key of the StartCalendarInterval dictionary is treated as a wildcard". ([Apple: CreatingLaunchdJobs](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html))
  The macOS crontab spool path: not determined.

## Script execution

PowerShell (Windows PowerShell 5.1 pages, `about_Logging`; PowerShell 7 pages differ):

- Script block logging: "When Script Block Logging is enabled, PowerShell logs the following events
  to the Microsoft-Windows-PowerShell/Operational log: EventId 4104 / 0x1008, Channel Operational,
  Level Verbose". ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging)) "When you enable Script Block Logging, PowerShell records the content of all
  script blocks that it processes." ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging)) It is not on by default: it is enabled by group policy
  ("Turn on PowerShell Script Block Logging") or the registry value `EnableScriptBlockLogging` under
  `PowerShell\ScriptBlockLogging`. ([Microsoft Learn: about_logging](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging))
- PowerShell 7: log `PowerShellCore/Operational`, same event id 4104; "Unlike Linux or macOS,
  Windows requires the event provider to be registered before events can be written to the event
  log."
  ([Microsoft Learn: about_logging_windows](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_logging_windows))
- Module logging: "If you enable this policy setting and specify one or more modules, PowerShell
  records pipeline execution events for the specified modules in the Windows PowerShell log in Event
  Viewer." and "By default, the LogPipelineExecutionDetails property of all modules is set to
  $false." ([Microsoft Learn: about_group_policy_settings](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_group_policy_settings?view=powershell-5.1)) The event ID (4103) is not stated on any page read: not cited.
- Sysmon and Security events record the PowerShell process, not the script text (see
  [Process creation](#process-creation)).
- Linux/macOS: PowerShell 7 on non-Windows platforms logs through syslog per
  `about_Logging_Non-Windows` (page not fetched): not determined.

## Named pipes

- Sysmon: "Event ID 17: PipeEvent (Pipe Created): This event generates when a named pipe is created.
  Malware often uses named pipes for interprocess communication." and "Event ID 18: PipeEvent (Pipe
  Connected): This event logs when a named pipe connection is made between a client and a server."
  ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Needs Sysmon. Pipe events have a
  filter tag of their own (`PipeEvent`) in a Sysmon configuration; whether the default settings
  log them, the page does not say.
- Security 5145 "A network share object was checked to see whether client can be granted desired
  access." (Audit Detailed File Share): Share Name `\\*\IPC$`, "Relative Target Name: relative name
  of the accessed target file or folder", access mask "CreatePipeInstance - For a named pipe, the
  right to create a pipe."
  ([Microsoft Learn: event-5145](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-5145))
  This covers remote pipe access over SMB only. Needs the Audit Detailed File Share subcategory.
- Linux and macOS named pipes are filesystem objects (FIFOs); no OS event log of creation is
  documented in the pages read: not determined.

## File creation

- Sysmon "Event ID 11: FileCreate: File create operations are logged when a file is created or
  overwritten. This event is useful for monitoring autostart locations, like the Startup folder, as
  well as temporary and download directories". ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Event 15 `FileCreateStreamHash` (alternate data
  streams) and 23/26 `FileDelete`/`FileDeleteDetected` also exist; event 23 "the deleted file is
  also saved in the ArchiveDirectory (which is C:\Sysmon by default)". ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon))
- Security 4663 "An attempt was made to access an object." "This event generates only if object's
  SACL has required ACE to handle specific access right use." ([Microsoft Learn: event-4663](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4663)) and 4656 "A handle to an object
  was requested." ([Microsoft Learn: event-4656](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4656)) Both need object auditing and a SACL on the folder (no default SACL).
- Registry value change: 4657 "A registry value was modified.": "This event generates only if "Set
  Value" auditing is set in registry key's SACL." ([Microsoft Learn: event-4657](https://learn.microsoft.com/en-us/previous-versions/windows/it-pro/windows-10/security/threat-protection/auditing/event-4657))
- Linux and macOS: no default file-creation event log; auditd watch rules are not default and not
  mapped here: not determined.

## DNS queries

- Windows client: Sysmon "Event ID 22: DNSEvent (DNS query): This event is generated when a process
  executes a DNS query, whether the result is successful or fails, cached or not." ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) Needs Sysmon.
  The built-in `Microsoft-Windows-DNS-Client/Operational` log: no Microsoft Learn page found for it:
  not determined.
- Windows DNS Server role (a server, not the client): "DNS audit logs are enabled by default" and
  "DNS analytical logs aren't enabled by default". ([Microsoft Learn: dns-logging-and-diagnostics](https://learn.microsoft.com/en-us/windows-server/networking/dns/dns-logging-and-diagnostics))
- Linux resolvers log queries only when asked: dnsmasq `--log-queries` ("Log the results of DNS
  queries handled by dnsmasq") ([dnsmasq: dnsmasq-man](https://thekelleys.org.uk/dnsmasq/docs/dnsmasq-man.html)); unbound `log-queries: <yes or no>` ("Prints one line per query
  to the log, with the log timestamp and IP address, name, type and class.") ([NLnet Labs: unbound.conf](https://nlnetlabs.nl/documentation/unbound/unbound.conf/)). systemd-resolved:
  `resolvectl log-level` changes its own log verbosity ([freedesktop.org: resolvectl](https://www.freedesktop.org/software/systemd/man/latest/resolvectl.html)); whether it logs each query name: not
  determined.
- macOS: not determined from Apple pages read.

## Execution records

- Prefetch: no Microsoft Learn page found that documents the Prefetch folder, file format or
  `EnablePrefetcher`. Microsoft Q&A results exist but are user posts, not vendor documentation, and
  are not cited. **Microsoft does not document it in the pages found.** Not determined.
- Amcache (`Amcache.hve`): same. Search found only Microsoft Q&A user posts. **Not documented by
  Microsoft in pages found.** Not determined.
- Shimcache/AppCompatCache, UserAssist, BAM, SRUM: not searched in vendor documentation; not
  determined.
- Windows event records of execution are in [Process creation](#process-creation) (4688, Sysmon 1).
- Linux: the closest documented records are `wtmp`/`utmp`/`lastlog` (logons,
  [Authentication logs](#authentication-logs)) and shell history ([Shells](#shells)); no system-wide
  "executed programs" file is documented in the pages read.
- macOS: not determined.

## Shells

Columns: startup files (system-wide and
per-user, login and interactive), history file and what moves it, when history is written, what
keeps commands out. "Not documented" means the manual named was read and says nothing.

| Shell | Startup files | History file and mover | When written | Kept out of history by default / switches |
| --- | --- | --- | --- | --- |
| bash | Login (or `--login`): "/etc/profile", then the first of "~/.bash_profile, ~/.bash_login, and ~/.profile"; on login shell exit "~/.bash_logout". Interactive non-login: "~/.bashrc". Non-interactive: `BASH_ENV`. Invoked as `sh`: "/etc/profile and ~/.profile". When run by sshd/rshd non-interactively: "~/.bashrc". ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html)) A system-wide `bashrc` file (for example `/etc/bash.bashrc`): not documented in the manual page | `HISTFILE`: "Bash assigns a default value of ~/.bash_history. If HISTFILE is unset or null, the shell does not save the command history when it exits." ([GNU: Bash-Variables](https://www.gnu.org/software/bash/manual/html_node/Bash-Variables.html)) Size: `HISTSIZE`, `HISTFILESIZE` ([GNU: Bash-Variables](https://www.gnu.org/software/bash/manual/html_node/Bash-Variables.html), [GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) | "When a shell with history enabled exits, Bash copies the last $HISTSIZE entries ... to the file named by $HISTFILE. If the histappend shell option is set ..., Bash appends the entries to the history file, otherwise it overwrites the history file." ([GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) Per session at exit, not per command. `history -a` appends the new lines now; `history -w` writes the list, overwriting. ([GNU: Bash-History-Builtins](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Builtins.html)) Timestamps only with `HISTTIMEFORMAT` set. ([GNU: Bash-History-Facilities](https://www.gnu.org/software/bash/manual/html_node/Bash-History-Facilities.html)) | "If HISTCONTROL is unset, or does not include a valid value, bash saves all lines read by the shell parser on the history list, subject to the value of HISTIGNORE." So nothing is excluded by default. `ignorespace`, `ignoredups`, `ignoreboth`, `erasedups` are the switches. ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html)) |
| zsh | "Commands are first read from /etc/zshenv", then `$ZDOTDIR/.zshenv`; login: `/etc/zprofile`, `$ZDOTDIR/.zprofile`; interactive: `/etc/zshrc`, `$ZDOTDIR/.zshrc`; login: `/etc/zlogin`, `$ZDOTDIR/.zlogin`; logout: `$ZDOTDIR/.zlogout`, `/etc/zlogout`. "If ZDOTDIR is unset, HOME is used instead." "Files listed above as being in /etc may be in another directory, depending on the installation." ([zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html)) | `HISTFILE`: "The file to save the history in when an interactive shell exits. If unset, the history is not saved." The manual states no default file name (`~/.zsh_history` is not in the pages read: not documented). `SAVEHIST`: "The maximum number of history events to save in the history file." ([zsh: Parameters](https://zsh.sourceforge.io/Doc/Release/Parameters.html)) | At interactive shell exit; `APPEND_HISTORY` (default option) appends "in the order that they exit"; `INC_APPEND_HISTORY` writes "as soon as they are entered"; `SHARE_HISTORY` also imports. ([zsh: Options](https://zsh.sourceforge.io/Doc/Release/Options.html)) "If RCS is unset when the shell exits, no history file will be saved." ([zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html)) | `EXTENDED_HISTORY` (off unless set) writes `: <beginning time>:<elapsed seconds>;<command>`. `HIST_IGNORE_SPACE` removes lines starting with a space (not marked default). `HISTORY_IGNORE` pattern skips entries. ([zsh: Options](https://zsh.sourceforge.io/Doc/Release/Options.html), [zsh: Parameters](https://zsh.sourceforge.io/Doc/Release/Parameters.html)) Apple Terminal's per-session `~/.zsh_sessions`: not documented by zsh; Apple's pages could not be read (HTTP 429). |
| fish | System: `$__fish_sysconf_dir/config.fish` ("usually /etc/fish/config.fish"), `/etc/fish/conf.d/`; user: "~/.config/fish/config.fish (or more precisely $XDG_CONFIG_HOME/fish/config.fish)", `~/.config/fish/conf.d/`; vendor snippets in `fish/vendor_conf.d` under `$XDG_DATA_DIRS`; universal variables in `.config/fish/fish_variables`. ([fish: language](https://fishshell.com/docs/current/language.html)) | "The command history is stored in the file ~/.local/share/fish/fish_history (or $XDG_DATA_HOME/fish/fish_history if that variable is set) by default." The variable `fish_history` sets a session name (`<session>_history`); "An empty string means history will not be stored at all." ([fish: interactive](https://fishshell.com/docs/current/interactive.html), [fish: history](https://fishshell.com/docs/current/cmds/history.html)) | "The shell automatically saves the history file"; the timing (per command or at exit) is not stated on the pages read: not documented. ([fish: history](https://fishshell.com/docs/current/cmds/history.html)) | "Prefixing the commandline with a space will prevent the entire line from being stored in the history ... but will not be stored on disk." Private mode: set `$fish_private_mode` or run `fish --private`. ([fish: interactive](https://fishshell.com/docs/current/interactive.html)) |
| sh / dash | "A login shell first reads commands from the files /etc/profile and .profile if they exist. If the environment variable ENV is set on entry to an interactive shell, or is set in the .profile of a login shell, the shell next reads commands from the file named in ENV." ([Debian man: dash.1.en](https://manpages.debian.org/bookworm/dash/dash.1.en.html)) | No `HISTFILE` in the dash manual (searched); history file: not documented. The manual has `fc` and `HISTSIZE` for in-memory history. ([Debian man: dash.1.en](https://manpages.debian.org/bookworm/dash/dash.1.en.html)) | not documented | not documented |
| ksh (ksh93) | "ENV ... $HOME/.kshrc"; `/etc/profile` then `$HOME/.profile` for login shells; `/etc/ksh.kshrc` on systems that support it ([Debian man: ksh93.1.en](https://manpages.debian.org/bookworm/ksh93u+m/ksh93.1.en.html)) | "The file $HOME/.sh_history is used if the HISTFILE variable is not set or if the file it names is not writable." `HISTSIZE` default 512. ([Debian man: ksh93.1.en](https://manpages.debian.org/bookworm/ksh93u+m/ksh93.1.en.html)) | not stated beyond "saved in a history file" | not documented |
| ksh (mksh) | System `/etc/profile`; user `~/.profile` (login), `~/.mkshrc` or `$ENV` (interactive); `/etc/suid_profile` for privileged shells. ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | `HISTFILE`: "If HISTFILE is unset or empty, no history file is used." No default name in that sentence (not documented); `HISTSIZE` default 2047. "several invocations of the shell will share history if their HISTFILE parameters all point to the same file." ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | "subsequent new commands ... are appended once they successfully compiled", i.e. per command. ([Debian man: mksh.1.en](https://manpages.debian.org/bookworm/mksh/mksh.1.en.html)) | not documented |
| tcsh / csh | Login: "/etc/csh.cshrc and /etc/csh.login", then `~/.tcshrc` (or `~/.cshrc`), then the contents of "~/.history (or the value of the histfile shell variable)", then `~/.login`; logout `/etc/csh.logout`, `~/.logout`. Non-login: `/etc/csh.cshrc` and `~/.tcshrc` or `~/.cshrc`. ([Debian man: tcsh.1.en](https://manpages.debian.org/bookworm/tcsh/tcsh.1.en.html)) | `histfile`; "~/.history is used if histfile is unset" (for `history -L/-M`). `savehist` sets how many lines are saved; second word `merge` merges with the existing file; third `lock`. ([Debian man: tcsh.1.en](https://manpages.debian.org/bookworm/tcsh/tcsh.1.en.html)) | not documented (the page says "If the first word of the savehist shell variable is set to a number, at most that many lines are saved"; the moment of saving is not stated in the lines read) | not documented |
| PowerShell, Windows PowerShell 5.1 and PowerShell 7 (PSReadLine) | Profiles (PowerShell 7): All Users All Hosts `$PSHOME\Profile.ps1`; Current User All Hosts `$HOME\Documents\PowerShell\Profile.ps1` on Windows, `~/.config/powershell/profile.ps1` on Linux and macOS; All Users `/opt/microsoft/powershell/7/profile.ps1` (Linux), `/usr/local/microsoft/powershell/7/profile.ps1` (macOS). ([Microsoft Learn: about_profiles](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_profiles)) Windows PowerShell 5.1 profile paths are not listed on that page except an example `$HOME\Documents\WindowsPowerShell\Microsoft.PowerShell_profile.ps1`: otherwise not documented | `HistorySavePath`: Windows `$Env:APPDATA\Microsoft\Windows\PowerShell\PSReadLine\$($Host.Name)_history.txt` (for example `ConsoleHost_history.txt`); non-Windows `$Env:XDG_DATA_HOME/powershell/PSReadLine/$($Host.Name)_history.txt` or `$HOME/.local/share/powershell/PSReadLine/$($Host.Name)_history.txt`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption)) The same page is the documentation for the PSReadLine module; it gives no separate path per edition (the per-edition path: not documented) | `HistorySaveStyle` default `SaveIncrementally`: "Save history after each command is executed and share across multiple instances of PowerShell". `SaveAtExit` "Append history file when PowerShell exits"; `SaveNothing`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption), [Microsoft Learn: get-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/get-psreadlineoption)) The built-in `Get-History` list is separate, in memory per session. ([Microsoft Learn: about_history](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_history)) | `AddToHistoryHandler` (default "None") with `SkipAdding` or `MemoryOnly`; `-HistorySaveStyle SaveNothing`. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption)) "Any command lines containing the following strings aren't written to the history file": `password`, `asplaintext`, `token`, `apikey`, `secret` (see the notes below). ([Microsoft Learn: about_PSReadLine](https://learn.microsoft.com/en-us/powershell/module/psreadline/about/about_psreadline)) |
| cmd.exe | `HKLM\Software\Microsoft\Command Processor\AutoRun` and `HKCU\...\AutoRun` ("they're executed before all other variables"). ([Microsoft Learn: cmd](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cmd)) | No history file documented. `doskey /history` "Displays all commands that are stored in memory." ([Microsoft Learn: doskey](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/doskey)) | in memory only per the doskey page; Microsoft does not state in a sentence that no file exists: not documented | not documented |

Notes for an investigator.

- Startup-file order matters for where `HISTFILE`-moving lines sit: bash `~/.bash_profile` or
  `~/.bashrc`, zsh `$ZDOTDIR/.zshrc` (and `~/.zshenv` if `ZDOTDIR` is set there), fish
  `config.fish`, PowerShell `$PROFILE` files, ksh `$ENV`. ([man7: bash.1](https://man7.org/linux/man-pages/man1/bash.1.html), [zsh: Files](https://zsh.sourceforge.io/Doc/Release/Files.html), [fish: language](https://fishshell.com/docs/current/language.html), [Microsoft Learn: about_profiles](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_profiles))
- A shell killed instead of exited does not write bash or zsh (no `INC_APPEND_HISTORY`) history
  at all; this follows from the quoted "when ... exits" sentences and is an inference.
- PSReadLine writes after each command by default, so a PowerShell history file can survive a killed
  session. ([Microsoft Learn: set-psreadlineoption](https://learn.microsoft.com/en-us/powershell/module/psreadline/set-psreadlineoption))
- PSReadLine leaves some lines out of its history file: "Any command lines containing the following
  strings aren't written to the history file": `password`, `asplaintext`, `token`, `apikey` and
  `secret`. Versions 2.2.0 and 2.3.4 changed what is filtered, and the page does not say whether
  2.0.0, the version Windows PowerShell 5.1 ships, filters at all.
  ([Microsoft Learn: about_PSReadLine](https://learn.microsoft.com/en-us/powershell/module/psreadline/about/about_psreadline),
  2026-12-13) So a credential command missing from the history file is not by itself a sign that
  the history was cleaned (inference).

## Persistence locations

- cron: `/etc/crontab`, `/etc/cron.d/`, `/var/spool/cron/` ([man7: cron.8](https://man7.org/linux/man-pages/man8/cron.8.html), [man7: crontab.5](https://man7.org/linux/man-pages/man5/crontab.5.html)).
- systemd unit search path (systemd.unit): system `/etc/systemd/system/*`, `/run/systemd/system/*`,
  `/usr/lib/systemd/system/*`; user `~/.config/systemd/user/*` (plus `/etc/systemd/system.control/*`
  and `.attached` variants). ([freedesktop.org: systemd.unit](https://www.freedesktop.org/software/systemd/man/latest/systemd.unit.html)) Timers and services are both unit files.
- launchd (macOS): "launch-on-demand system-level daemon from the property list files found in
  /System/Library/LaunchDaemons/ and /Library/LaunchDaemons/" and agents from "/System/Library/
  LaunchAgents, /Library/LaunchAgents, and the user's individual Library/LaunchAgents directory."
  ([Apple: CreatingLaunchdJobs](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html))
  Keys: `Label`, `Program`, `RunAtLoad`, `KeepAlive`, `StartInterval`, `StartCalendarInterval`,
  `WatchPaths`, `StandardOutPath`.
  ([Apple man page: launchd.plist.5](https://keith.github.io/xcode-man-pages/launchd.plist.5.html),
  a third-party copy of Apple's man page) macOS Login Items: Apple's archive page could not be read,
  so not determined.
- Windows Run keys: "HKEY_LOCAL_MACHINE\Software\Microsoft\Windows\CurrentVersion\Run", `RunOnce`,
  and the same under `HKEY_CURRENT_USER`. "By default, the value of a RunOnce key is deleted before
  the command line is run." ([Microsoft Learn: run-and-runonce-registry-keys](https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys))
- Windows Startup folders (Known Folders): FOLDERID_Startup default path
  `%APPDATA%\Microsoft\Windows\Start Menu\Programs\StartUp`; FOLDERID_CommonStartup default path
  `%ALLUSERSPROFILE%\Microsoft\Windows\Start Menu\Programs\StartUp`. ([Microsoft Learn: knownfolderid](https://learn.microsoft.com/en-us/windows/win32/shell/knownfolderid))
- Windows services: `HKEY_LOCAL_MACHINE\System\CurrentControlSet\Services\<name>` ([Microsoft Learn: nf-winsvc-createservicea](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-createservicea)); scheduled
  tasks: see [Scheduled tasks](#scheduled-tasks) (disk folder not determined).
- Windows WMI event subscriptions: the repository holds namespaces such as `root\subscription` ("The
  WMI service creates some namespaces such as root\default, root\cimv2, and root\subscription at
  system startup").
  ([Microsoft Learn: wmi-architecture](https://learn.microsoft.com/en-us/windows/win32/wmisdk/wmi-architecture))
  The repository's files on disk (usually `System32\wbem\Repository`) are not named on pages read:
  only "WMI MOF and DLL files are located in %WINDIR%\System32\Wbem". Disk path of the repository:
  not determined. Sysmon 19, 20, 21 record filter, consumer and binding registration.
  ([Microsoft Learn: sysmon](https://learn.microsoft.com/en-us/sysinternals/downloads/sysmon)) The
  `Microsoft-Windows-WMI-Activity/Operational` event IDs (5861 etc.) are not named on the page read:
  not determined.
  ([Microsoft Learn: tracing-wmi-activity](https://learn.microsoft.com/en-us/windows/win32/wmisdk/tracing-wmi-activity))

## Temp directories

### Linux

- systemd: "/tmp/ and /var/tmp/ are two world-writable directories Linux systems provide for
  temporary files. The former is typically on tmpfs and thus backed by RAM/swap, and flushed out on
  each reboot. The latter is typically a proper, persistent file system". ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/)) So `/tmp` files do
  not survive reboot on a tmpfs `/tmp`; `/var/tmp` files do.
- "By default files in /tmp/ are cleaned up after 10 days, and those in /var/tmp after 30 days." (by
  `systemd-tmpfiles`, "files that have neither been changed nor read within a specific time frame").
  ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/)) Rules live in `/etc/tmpfiles.d/*.conf`, `/run/tmpfiles.d/*.conf`, `/usr/lib/tmpfiles.d/*.conf`
  ([freedesktop.org: tmpfiles.d](https://www.freedesktop.org/software/systemd/man/latest/tmpfiles.d.html)); the clean job is `systemd-tmpfiles-clean.service`/`.timer`. ([freedesktop.org: systemd-tmpfiles](https://www.freedesktop.org/software/systemd/man/latest/systemd-tmpfiles.html))
- Whether `/tmp` is tmpfs on a given distribution: the systemd page says "typically"; the page on
  API file systems says how to remove the tmpfs mount ("systemctl mask tmp.mount"). Which
  distributions default to tmpfs: not determined (no distribution page read states it). ([systemd.io: API_FILE_SYSTEMS](https://systemd.io/API_FILE_SYSTEMS/))
- `/dev/shm`: "On Linux, shared memory objects are created in a (tmpfs(5)) virtual filesystem,
  normally mounted under /dev/shm." ([man7: shm_overview.7](https://man7.org/linux/man-pages/man7/shm_overview.7.html)) tmpfs: "If a tmpfs filesystem is unmounted, its contents
  are discarded (lost)." ([man7: tmpfs.5](https://man7.org/linux/man-pages/man5/tmpfs.5.html)) The pages read do not state an age-based cleanup for `/dev/shm`: not
  determined; content is in RAM/swap only.
- A service with `PrivateTmp=` sees private sub-directories of `/tmp` and `/var/tmp` ("they are
  private sub-directories of the host's real /tmp/ and /var/tmp/"). ([systemd.io: TEMPORARY_DIRECTORIES](https://systemd.io/TEMPORARY_DIRECTORIES/))

### macOS

- "/tmp—Contains temporary files created by apps and the system."
  ([Apple: FileSystemOverview](https://developer.apple.com/library/archive/documentation/FileManagement/Conceptual/FileSystemProgrammingGuide/FileSystemOverview/FileSystemOverview.html))
  Per-user temp folder: from `confstr(3)`: `_CS_DARWIN_USER_TEMP_DIR` "Provides the path to a user's
  temporary items directory ... created with access permissions of 0700". "By default, files in this
  location may be cleaned (removed) by the system if they are not accessed in 3 days."
  ([Apple man page: confstr.3](https://keith.github.io/xcode-man-pages/confstr.3.html), a
  third-party copy of Apple's man page) The page does not give the path
  (`/private/var/folders/...`): not determined from vendor pages. Apple's File System Programming
  Guide: "If you do not delete temporary files after three days, the system may delete them for you
  whether you are using them or not."
  ([Apple: AccessingFilesandDirectories](https://developer.apple.com/library/archive/documentation/FileManagement/Conceptual/FileSystemProgrammingGuide/AccessingFilesandDirectories/AccessingFilesandDirectories.html))
- Cleanup of `/tmp` on macOS (periodic scripts, reboot clearing): not determined. Apple's
  `periodic(8)` page could not be read.

### Windows

- `GetTempPath` "checks for the existence of environment variables in the following order and uses
  the first path found: The path specified by the TMP environment variable. The path specified by
  the TEMP environment variable. The path specified by the USERPROFILE environment variable. The
  Windows directory." ([Microsoft Learn: nf-fileapi-gettemppatha](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppatha))
- `GetTempPath2`: "When calling this function from a process running as SYSTEM it will return the
  path C:\Windows\SystemTemp, which is inaccessible to non-SYSTEM processes." ([Microsoft Learn: nf-fileapi-gettemppath2a](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppath2a)) Older SYSTEM
  processes use `GetTempPath`; the page read does not state what `C:\Windows\Temp` is used for:
  `C:\Windows\Temp` as a location is not described on the pages read: not determined.
- Storage Sense: "By default, Storage Sense is enabled and set to run automatically when disk space
  is running low." Policy "Allow Storage Sense Temporary Files Cleanup"; run cadence default "0 -
  Only when disk space is low (default)". ([Microsoft Learn: storage-sense](https://learn.microsoft.com/en-us/windows/configuration/storage/storage-sense)) The page read does not give an age for temp files.
- Disk Cleanup (`cleanmgr`): "You can safely delete temporary files that haven't been modified
  within the last week."
  ([Microsoft Learn: cleanmgr](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cleanmgr))
  (an old page: it mentions `C:\Winnt`.) Nothing clears `%TEMP%` at reboot in pages read: a Windows
  temp file survives a reboot unless Storage Sense, Disk Cleanup or a program removes it (inference
  from the absence; not stated by Microsoft).
