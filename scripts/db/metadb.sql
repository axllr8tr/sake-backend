--
-- PostgreSQL database dump
--

-- Dumped from database version 17.2
-- Dumped by pg_dump version 17.2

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

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: channels; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.channels (
    chan_id bigint NOT NULL,
    owner bigint NOT NULL,
    is_public boolean,
    chan_type smallint,
    default_perms bigint
);


ALTER TABLE public.channels OWNER TO postgres;

--
-- Name: channels_meta; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.channels_meta (
    chan_id bigint,
    display_name character varying(255),
    description character varying(4096),
    avatar bigint
);


ALTER TABLE public.channels_meta OWNER TO postgres;

--
-- Name: messages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.messages (
    mesg_id bigint NOT NULL,
    user_id bigint NOT NULL,
    chan_id bigint NOT NULL,
    mesg_content character varying(16384),
    mesg_type smallint,
    ref bigint
);


ALTER TABLE public.messages OWNER TO postgres;

--
-- Name: peers; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.peers (
    chan_id bigint NOT NULL,
    user_id bigint NOT NULL,
    perms bigint
);


ALTER TABLE public.peers OWNER TO postgres;

--
-- Name: user_profiles; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.user_profiles (
    profile_id bigint NOT NULL,
    user_id bigint,
    display_name character varying(255),
    user_status character varying(255),
    activity smallint,
    color0 integer,
    color1 integer,
    color2 integer,
    color3 integer,
    bio character varying(8192),
    user_title character varying(192),
    title_color integer,
    avatar bigint
);


ALTER TABLE public.user_profiles OWNER TO postgres;

--
-- Name: user_tokens; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.user_tokens (
    user_id bigint,
    secret character varying(72),
    flags smallint,
    valid_thru bigint,
    secret_refresh character varying(72)
);


ALTER TABLE public.user_tokens OWNER TO postgres;

--
-- Name: users_core; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.users_core (
    user_id bigint NOT NULL,
    email character varying(256),
    hash character varying(80) NOT NULL,
    spec smallint,
    flags bigint,
    flags2 bigint,
    created bigint,
    dummy smallint,
    username character varying(255)
);


ALTER TABLE public.users_core OWNER TO postgres;

--
-- Name: channels channels_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.channels
    ADD CONSTRAINT channels_pkey PRIMARY KEY (chan_id);


--
-- Name: messages messages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_pkey PRIMARY KEY (mesg_id);


--
-- Name: user_profiles user_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_pkey PRIMARY KEY (profile_id);


--
-- Name: user_profiles user_profiles_user_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_user_id_key UNIQUE (user_id);


--
-- Name: users_core users_core_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users_core
    ADD CONSTRAINT users_core_pkey PRIMARY KEY (user_id);


--
-- Name: channels_meta channels_meta_chan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.channels_meta
    ADD CONSTRAINT channels_meta_chan_id_fkey FOREIGN KEY (chan_id) REFERENCES public.channels(chan_id);


--
-- Name: messages messages_chan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_chan_id_fkey FOREIGN KEY (chan_id) REFERENCES public.channels(chan_id);


--
-- Name: messages messages_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users_core(user_id);


--
-- Name: peers peers_chan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.peers
    ADD CONSTRAINT peers_chan_id_fkey FOREIGN KEY (chan_id) REFERENCES public.channels(chan_id);


--
-- Name: peers peers_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.peers
    ADD CONSTRAINT peers_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users_core(user_id);


--
-- Name: user_profiles user_profiles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users_core(user_id);


--
-- Name: user_tokens user_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.user_tokens
    ADD CONSTRAINT user_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users_core(user_id);


--
-- PostgreSQL database dump complete
--

