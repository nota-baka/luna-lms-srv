--
-- PostgreSQL database dump
--

\restrict wbsf0Xr2nk1p44AT67HcFHz93mS2bPqGNgxTrb3W3abot9sg1Qfip7GGmCoWkhG

-- Dumped from database version 19.0 (Debian 19.0-2.pgdg13+1)
-- Dumped by pg_dump version 19.0 (Debian 19.0-2.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Data for Name: accounts; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.accounts (id, role, name, email_address, password_hash) FROM stdin;
01a22828-049b-7cd8-b20e-ac217207a763	student	Alice	alice@example.com	\\x2432612431322431624156677073732f36714947474774446252664b65365374737a6562346a78667942453838686c4c6332343230526458434e7432
01a27dbe-c003-754d-93d5-ce4feca57846	administrator	admin	admin@example.com	\\x24326124313024442f3848446d61685762557971776664524e4f625375416b62694a47324a77383575374a4b67556c66773649735a414737582f5061
\.


--
-- Data for Name: accounts_totp; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.accounts_totp (account_id, name, secret_enc, last_used_step, failed_attempts, locked_until, confirmed) FROM stdin;
\.


--
-- Data for Name: accounts_totp_attempts; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.accounts_totp_attempts (id, account_id, expires_at) FROM stdin;
\.


--
-- Data for Name: courses; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.courses (id, title, description, keywords, starts_at, ends_at) FROM stdin;
01a2751f-b156-738c-9935-0cb0ff9cd444	Web Dev Course	Build modern responsive web applications from scratch.	{web,html,css,javascript}	2026-12-04 00:00:00+00	\N
01a2751f-b156-7867-97be-73e3b7a9ece5	Cybersec Course	Learn network defense, threat hunting, and ethical hacking.	{security,cybersecurity,networking,pentest}	2026-12-05 00:00:00+00	2026-12-12 00:00:00+00
01a2751f-b156-7886-836e-0811c803fbdb	Cloud Architecture	Design scalable cloud systems and distributed infrastructure.	{cloud,architecture,devops,containers}	2026-12-06 00:00:00+00	2027-01-13 00:00:00+00
01a2751f-b156-7892-a18b-6f3767ec6da3	Data Engineering	Create reliable data pipelines and analytics warehouses.	{data,etl,sql,pipelines}	2027-01-23 00:00:00+00	\N
01a2751f-b156-789b-9065-1524a6f73676	AI Foundations	Explore machine learning models, prompts, and workflows.	{ai,machine-learning,llm,python}	2027-01-13 00:00:00+00	2027-01-28 00:00:00+00
01a2751f-b156-78a4-a0b1-7bb53312a8d7	SQL Mastery	Write faster queries, indexes, and relational schemas.	{sql,postgres,database,indexing}	2026-12-09 00:00:00+00	2026-12-28 00:00:00+00
01a2751f-b156-78b5-aeef-74c95b4c6570	Linux Essentials	Navigate shell tools, permissions, and system services.	{linux,cli,bash,sysadmin}	2026-12-11 00:00:00+00	\N
01a2751f-b156-78be-a6ef-14a50a680ec1	API Design	Build clean REST and GraphQL backend services.	{api,backend,rest,graphql}	2026-12-21 00:00:00+00	2027-01-04 00:00:00+00
01a2751f-b156-78c6-b8e7-87e337450d69	Mobile App Dev	Develop cross-platform mobile apps with clean state.	{mobile,ios,android,ui}	2026-12-29 00:00:00+00	2027-02-12 00:00:00+00
01a2751f-b156-78ce-a018-8d7de1ce2e4a	Git Workflows	Manage branches, rebases, and team code reviews.	{git,version-control,collaboration,ci}	2027-01-03 00:00:00+00	\N
\.


--
-- Data for Name: courses_managers; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.courses_managers (account_id, course_id) FROM stdin;
\.


--
-- Data for Name: courses_participants; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.courses_participants (account_id, course_id, confirmed) FROM stdin;
01a22828-049b-7cd8-b20e-ac217207a763	01a2751f-b156-738c-9935-0cb0ff9cd444	f
01a22828-049b-7cd8-b20e-ac217207a763	01a2751f-b156-7867-97be-73e3b7a9ece5	f
01a22828-049b-7cd8-b20e-ac217207a763	01a2751f-b156-7886-836e-0811c803fbdb	f
01a22828-049b-7cd8-b20e-ac217207a763	01a2751f-b156-7892-a18b-6f3767ec6da3	f
01a22828-049b-7cd8-b20e-ac217207a763	01a2751f-b156-789b-9065-1524a6f73676	f
\.


--
-- Data for Name: devices; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.devices (id, account_id, last_online_at, session_token_hash, session_expires_at) FROM stdin;
\.


--
-- Data for Name: files_attachments; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.files_attachments (id, location, size, hash, attached_to, attachment_id) FROM stdin;
\.


--
-- Data for Name: forum_private_messages; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.forum_private_messages (id, sender_id, receiver_id, content, pinned, file_added, created_at, modified_at) FROM stdin;
\.


--
-- Data for Name: forum_threads; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.forum_threads (id, title, creator_id, course_id, pinned, created_at) FROM stdin;
\.


--
-- Data for Name: forum_threads_messages; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.forum_threads_messages (id, sender_id, thread_id, content, pinned, file_added, created_at, modified_at) FROM stdin;
\.


--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.notifications (id, receiver_id, type, content, source_id, created_at, read_at) FROM stdin;
\.


--
-- Data for Name: tasks; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.tasks (id, title, visible, starts_at, ends_at, max_session_time, course_id) FROM stdin;
01a2b763-0889-7eae-bb72-59c23c8610fb	Introduction to Linux & Shell Basics	t	2026-12-21 09:00:00+00	2026-12-21 11:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-789d-b3b2-153968ef7c23	File System Hierarchy Standard (FHS)	t	2026-12-21 11:30:00+00	2026-12-21 13:30:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-78cb-9bec-a15e10ece934	Understanding Linux Permissions (chmod/chown)	t	2026-12-22 09:00:00+00	2026-12-22 11:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-78db-a1be-58aaacd58785	Essential Shell Commands (ls, cd, pwd)	t	2026-12-22 11:30:00+00	2026-12-22 13:00:00+00	5400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-78e7-bcdd-cb615af7aed6	Process Management (ps, kill, top)	t	2026-12-23 09:00:00+00	2026-12-23 11:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-78fc-9465-8ff507c6b6ab	Introduction to Bash Scripting	t	2026-12-23 11:30:00+00	2026-12-23 14:00:00+00	9000	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-790a-b071-77aa791bcdae	Networking Basics in Linux (ip, ping)	t	2026-12-24 09:00:00+00	2026-12-24 11:30:00+00	9000	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7916-97e9-0342d40a2d91	System Services Overview (systemd)	t	2026-12-24 12:00:00+00	2026-12-24 14:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7921-b603-5c89634c0682	Module 1 Quiz: Shell Commands	t	2026-12-28 09:00:00+00	2026-12-28 10:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-792c-841a-283ff735ce86	Live Test: Permissions Challenge	t	2026-12-29 14:00:00+00	2026-12-29 16:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7937-b4d2-7911d9a20a37	Assessment: FHS Knowledge Check	f	2027-01-01 09:00:00+00	2027-01-01 11:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7942-996a-c4cd74301312	Mid-Course Exam Simulation	t	2027-01-03 10:00:00+00	2027-01-04 00:00:00+00	21600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-794d-83ef-662315e3ff4b	Live Session: Advanced Scripting Workshop	t	2026-12-25 14:00:00+00	2026-12-25 18:00:00+00	14400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7958-818d-dd733d72aa3a	Timed Drill: Basic Command Execution	t	2026-12-26 10:00:00+00	2026-12-26 10:40:00+00	2400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7963-97c4-de9f397f9e70	Live Session: Service Configuration Deep Dive	t	2026-12-27 11:00:00+00	2026-12-27 15:00:00+00	14400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-796e-a4c5-fb232194d750	Hands-on Lab: User and Group Management	t	2026-12-21 15:00:00+00	\N	10800	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-797d-abe0-330b03f29446	Practice Set: Piping and Redirection	t	2026-12-22 15:00:00+00	\N	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-798a-99d3-3ddc5d5be116	Troubleshooting Guide: Common Errors	t	2026-12-23 15:00:00+00	\N	\N	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7996-894c-c4a244c8783c	Review Session: Security Best Practices	t	2026-12-24 15:00:00+00	2026-12-24 17:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79a2-8c4b-0cb909b95ed6	Deep Dive: Regular Expressions in Bash	t	2026-12-25 10:00:00+00	2026-12-25 13:00:00+00	10800	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79ad-b09f-ae47a2f78e48	Test: Scripting Logic Flow	t	2026-12-27 09:00:00+00	2026-12-27 10:30:00+00	5400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79b9-ba83-f511b9ad0cc1	Lecture: Package Management (apt/yum)	t	2026-12-28 10:00:00+00	2026-12-28 12:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79c3-951c-cceceb8aa127	Assessment: Command Syntax Proficiency	f	2026-12-30 14:00:00+00	2026-12-30 16:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79ce-b0a4-587e06390414	Live Test: Networking Configuration	t	2027-01-01 14:00:00+00	2027-01-01 15:30:00+00	5400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79e1-935d-c12890215155	Advanced Topic: Cron Jobs Scheduling	t	2026-12-26 14:00:00+00	\N	10800	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79ee-81d5-bbf801da5c10	Quiz: System Boot Process	t	2026-12-27 14:00:00+00	2026-12-27 15:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-79f9-a0c0-876fbc119413	Lecture: Disk Space Management (df, du)	t	2026-12-28 14:00:00+00	2026-12-28 16:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a04-a11a-3e6cfce07a6d	Timed Drill: File Searching with find	t	2026-12-29 10:00:00+00	2026-12-29 11:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a0f-804b-b998f0f027d7	Lecture: Environment Variables	t	2027-01-02 09:00:00+00	2027-01-02 10:30:00+00	5400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a1a-8878-d75a7d5ef6df	Practice: I/O Redirection Scenarios	t	2027-01-02 11:00:00+00	\N	10800	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a26-9617-7ee9e57c1b0e	Assessment: Permissions & Ownership Final Check	t	2027-01-04 09:00:00+00	2027-01-04 10:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a31-9a73-5152f3855df9	Live Session: Debugging Scripts	t	2026-12-29 11:00:00+00	2026-12-29 15:00:00+00	14400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a3c-acca-52a04ee04fd1	Lecture: Archiving and Compression (tar, gzip)	t	2026-12-26 11:00:00+00	2026-12-26 13:00:00+00	7200	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a47-b035-9d8d115b8168	Drill: Command Chaining (&&, ||)	t	2026-12-21 13:00:00+00	2026-12-21 14:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a52-a83f-d3ecccb6e55f	Lecture: Hard Links vs Symbolic Links	t	2026-12-24 10:00:00+00	2026-12-24 11:30:00+00	5400	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a5d-9637-03b61b941c2a	Quiz: Process ID and Status	t	2026-12-23 10:00:00+00	2026-12-23 11:00:00+00	3600	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b763-088a-7a68-ae61-870a5dbe0ec3	Advanced Practice: Networking Tools (netstat, ss)	t	2027-01-03 13:00:00+00	\N	10800	01a2751f-b156-78b5-aeef-74c95b4c6570
01a2b76c-aaef-7620-852d-bab35ce49a5c	HTML Fundamentals: Structure and Semantics	t	2026-12-04 10:00:00+00	2026-12-04 12:30:00+00	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7c47-a1a9-9b48be3f0137	HTML Forms and Input Validation Lab	t	2026-12-05 09:00:00+00	\N	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7cf1-aa89-c422ae687943	Assessment: Basic HTML Structure Quiz	t	2026-12-08 14:00:00+00	2026-12-08 15:00:00+00	3600	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d14-9682-7320bfbf3567	CSS Selectors and Specificity Rules	t	2026-12-10 10:00:00+00	2026-12-10 12:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d29-a92b-4633bd7377f3	CSS Box Model and Layout Concepts	t	2026-12-11 14:00:00+00	\N	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d41-8227-56112e87c941	Hands-on Lab: Basic Styling with CSS	t	2026-12-12 09:00:00+00	2026-12-12 11:30:00+00	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d56-8202-078b182e2d4a	Timed Drill: CSS Selector Challenge	t	2026-12-15 10:00:00+00	2026-12-15 11:00:00+00	3600	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d6a-8fee-d274dbc14381	Introduction to Responsive Design	t	2026-12-18 11:00:00+00	2026-12-18 13:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d81-810b-0a1a53df3a88	Media Queries Deep Dive	t	2026-12-19 14:00:00+00	\N	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7d98-81b3-cbc49a1a4a52	Live Session: Building a Responsive Landing Page	t	2026-12-21 09:00:00+00	2026-12-21 14:00:00+00	18000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7dac-83c3-f74d3238004c	CSS Flexbox Mastery	t	2026-12-22 10:00:00+00	2026-12-22 13:00:00+00	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7dc2-9fc3-6b7660daa470	CSS Grid Layout Implementation	t	2026-12-23 14:00:00+00	\N	14400	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7dd6-affa-e221b75cb204	Assessment: Flexbox/Grid Challenge	f	2026-12-26 09:00:00+00	2026-12-26 11:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7dea-b8e1-6c8b392a2ae0	JS Basics: Variables, Types, and Operators	t	2026-12-28 10:00:00+00	2026-12-28 12:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7dff-aea8-74ab72586b7e	JS Control Flow: Loops and Conditionals	t	2026-12-29 14:00:00+00	\N	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e12-81a2-2e8aaaa11a14	JS Arrays and Objects Manipulation	t	2026-12-30 09:00:00+00	2026-12-30 11:30:00+00	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e27-af07-df1db2369a0d	Timed Drill: JS Syntax Quizzing	t	2026-12-31 10:00:00+00	2026-12-31 10:40:00+00	2400	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e3d-a061-5bfce5f62801	DOM Introduction: Selecting Elements	t	2027-01-02 11:00:00+00	\N	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e51-800e-3d0469c2ca7f	JS Event Listeners and Handlers	t	2027-01-03 14:00:00+00	2027-01-03 16:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e6d-9bfe-7ba54d4a9df9	Hands-on Lab: Interactive To-Do List	t	2027-01-05 09:00:00+00	\N	14400	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7e8b-9b1d-a8c81a91c3c3	JS Asynchronous Programming (Promises)	t	2027-01-08 10:00:00+00	2027-01-08 12:30:00+00	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7ea3-b62b-630f9f456cca	Connecting JS to the Web API (Fetch)	t	2027-01-09 14:00:00+00	\N	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7ed0-95ed-fe3d40692c12	Review: Full Stack Concepts Overview	t	2027-01-12 10:00:00+00	2027-01-12 12:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7ef2-8c5a-352adb826465	Final Project Prep: Responsive Design Review	t	2027-01-15 10:00:00+00	\N	\N	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f0c-9f71-80aef840d894	CSS: SASS/LESS Introduction (Conceptual)	t	2026-12-04 14:00:00+00	2026-12-04 16:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f20-9141-703cfcdec828	JS: Scope and Closures Deep Dive	t	2026-12-17 10:00:00+00	\N	10800	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f39-afd7-d19b36e84443	HTML Accessibility (ARIA Roles)	t	2026-12-19 09:00:00+00	2026-12-19 11:00:00+00	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f4e-a805-244e426116d6	CSS Transitions and Animations Lab	t	2026-12-20 11:00:00+00	2026-12-20 13:30:00+00	9000	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f63-8b2f-daf4fd2c015c	JS: Error Handling with try...catch	t	2026-12-21 13:00:00+00	\N	7200	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaef-7f7b-9f00-be9fe0d5c6f7	Test: Comprehensive Web Dev Skills Check	t	2027-01-01 10:00:00+00	2027-01-01 11:30:00+00	5400	01a2751f-b156-738c-9935-0cb0ff9cd444
01a2b76c-aaf0-78a4-be01-b8e44460afd7	Project Milestone 1: Static Page Build	t	2027-01-04 09:00:00+00	\N	14400	01a2751f-b156-738c-9935-0cb0ff9cd444
\.


--
-- Data for Name: tasks_questions; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.tasks_questions (id, task_id, "position", content, file_added, correct_answer, max_score) FROM stdin;
\.


--
-- Data for Name: tasks_answers; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.tasks_answers (id, question_id, account_id, content, file_added, confirmed_at, score, scored_at) FROM stdin;
\.


--
-- Data for Name: tasks_sessions; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.tasks_sessions (id, task_id, account_id, started_at, ended_at) FROM stdin;
\.


--
-- PostgreSQL database dump complete
--

\unrestrict wbsf0Xr2nk1p44AT67HcFHz93mS2bPqGNgxTrb3W3abot9sg1Qfip7GGmCoWkhG

