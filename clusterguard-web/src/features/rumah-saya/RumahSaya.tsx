// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

import { FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../../services/apiClient";

function Registry({ path, title, hint }: { path: string; title: string; hint: string }) {
  const qc = useQueryClient();
  const url = "/household/" + path;
  const list = useQuery({ queryKey: [path], queryFn: () => api<{ id: string; name: string }[]>(url) });
  const add = useMutation({ mutationFn: (name: string) => api(url, { name }), onSuccess: () => qc.invalidateQueries({ queryKey: [path] }) });
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    add.mutate(String(new FormData(form).get("name")), { onSuccess: () => form.reset() });
  }
  return (
    <section className="mb-8">
      <h2 className="text-xl font-bold">{title}</h2>
      <ul>{list.data?.map((i) => <li key={i.id} className="border-b py-2">{i.name}</li>)}</ul>
      <form onSubmit={submit} className="mt-2 flex gap-2">
        <input name="name" required placeholder={hint} aria-label={hint} className="flex-1 rounded bg-white p-2" />
        <button disabled={add.isPending} className="rounded bg-teal-800 px-4 text-white">Add</button>
      </form>
      <p role="alert">{(add.error ?? list.error)?.message}</p>
    </section>
  );
}

export const RumahSaya = () => (
  <>
    <Registry path="members" title="Family Members" hint="Full name" />
    <Registry path="vehicles" title="Vehicles" hint="License plate" />
  </>
);
