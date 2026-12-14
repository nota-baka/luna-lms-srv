--
-- PostgreSQL database dump
--

\restrict Vfqi1phAH3v0ClvSqwIUMDHDUd1RQH6U7txQz8SR4tqY7QuW750VAgiMndQ3QFe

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
\.


--
-- Data for Name: courses_managers; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.courses_managers (account_id, course_id, main_manager) FROM stdin;
\.


--
-- Data for Name: courses_participants; Type: TABLE DATA; Schema: public; Owner: testuser
--

COPY public.courses_participants (account_id, course_id, confirmed) FROM stdin;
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

\unrestrict Vfqi1phAH3v0ClvSqwIUMDHDUd1RQH6U7txQz8SR4tqY7QuW750VAgiMndQ3QFe

