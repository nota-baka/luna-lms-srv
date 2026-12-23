--
-- PostgreSQL database dump
--

\restrict qtMMdKiLANLB0gFalv88y9HnobngGdLhjdF5HsgZ4qpZuVP91pvowBoZYnM8rRT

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
01a27516-b138-789d-8ca4-0017ded3b649	01a22828-049b-7cd8-b20e-ac217207a763	2026-12-14 15:05:51.160537+00	\\xcf64493f10419621fd3daf132876afbc6ec8f75d473a38afa64931357090f19e	2026-12-14 15:15:51.160537+00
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

COPY public.tasks (id, title, visible, starts_at, ends_at, max_session_time) FROM stdin;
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

\unrestrict qtMMdKiLANLB0gFalv88y9HnobngGdLhjdF5HsgZ4qpZuVP91pvowBoZYnM8rRT

