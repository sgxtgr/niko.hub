"""Reproduce descriptive statistics and cluster-aware exploratory comparisons."""
import argparse
import hashlib
import json
from pathlib import Path
from uuid import UUID
import numpy as np
import pandas as pd
from scipy import stats
import matplotlib.pyplot as plt


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', type=Path, default=Path(__file__).resolve().parents[3] / 'data/exports/pseudo_students_sample.csv')
    parser.add_argument('--output', type=Path, default=Path(__file__).parent)
    args = parser.parse_args()
    x = pd.read_csv(args.input)
    assert len(x) and not x.isna().any().any() and x.submission_id.is_unique
    for value in x.submission_id:
        UUID(value)
    assert pd.to_datetime(x.submitted_at, utc=True, errors='raise').notna().all()
    assert x.submitted_at.str.endswith('Z').all()
    for col, allowed in {'mode':['practice','simulation'], 'status':['processed','rejected'], 'grading_status':['checked','pending_expert_review'], 'profile_level':['beginner','intermediate','advanced']}.items():
        assert x[col].isin(allowed).all()
    for col in ['primary_score','maximum_score','proctor_event_count','processing_latency_ms','idempotency_replay_count']:
        assert (x[col]>=0).all() and (x[col]%1==0).all()
    assert (x.maximum_score>0).all() and (x.primary_score<=x.maximum_score).all()
    assert x.groupby('test_version_id').test_id.nunique().max()==1
    assert x.maximum_score.eq(5).all() and x.status.eq('processed').all()
    groups = list(x.groupby('student_id'))
    assert all(len(g)==2 and g['mode'].nunique()==1 for _,g in groups)
    y=x.primary_score.to_numpy(); rng=np.random.default_rng(20261127)
    matrix=np.stack([g.primary_score.to_numpy() for _,g in groups])
    boot=matrix[rng.integers(0,len(groups),size=(20000,len(groups)))].mean(axis=(1,2))
    student=x.groupby(['student_id','mode']).primary_score.mean().reset_index()
    a=student.loc[student['mode']=='practice','primary_score'].to_numpy(); b=student.loc[student['mode']=='simulation','primary_score'].to_numpy()
    diff=float(b.mean()-a.mean()); pooled=np.r_[a,b]
    perm=np.array([np.mean(z[len(a):])-np.mean(z[:len(a)]) for z in (rng.permutation(pooled) for _ in range(20000))])
    tests=[{'comparison':'simulation - practice','effect':diff,'n':len(student),'p':float((1+(abs(perm)>=abs(diff)-1e-12).sum())/20001)}]
    # Within-student contrasts; only pairs with both specified profiles contribute.
    for lo,hi in [('beginner','intermediate'),('beginner','advanced'),('intermediate','advanced')]:
        d=np.array([g.loc[g.profile_level==hi,'primary_score'].mean()-g.loc[g.profile_level==lo,'primary_score'].mean() for _,g in groups if {lo,hi}<=set(g.profile_level)])
        if len(d):
            p=stats.binomtest(int((d>0).sum()),int((d!=0).sum()),.5).pvalue if (d!=0).any() else 1.
            tests.append({'comparison':hi+' - '+lo,'effect':float(d.mean()),'n':len(d),'p':float(p),'nonzero':int((d!=0).sum())})
    running=0
    for i,t in enumerate(sorted(tests,key=lambda t:t['p'])):
        running=max(running,min(1,t['p']*(len(tests)-i))); t['holm_p']=running
    r={'sha256':hashlib.sha256(args.input.read_bytes()).hexdigest(),'seed':20261127,'works':len(x),'students':len(groups),'processed':int(x.status.eq('processed').sum()),'checked':int(x.grading_status.eq('checked').sum()),'pending':int(x.grading_status.ne('checked').sum()),'mean':float(y.mean()),'median':float(np.median(y)),'min':int(y.min()),'max':int(y.max()),'variance_population':float(y.var()),'variance_sample':float(y.var(ddof=1)),'sd_sample':float(y.std(ddof=1)),'quartiles':np.quantile(y,[.25,.5,.75]).tolist(),'cluster_bootstrap_ci':np.quantile(boot,[.025,.975]).tolist(),'frequency':{str(i):int((y==i).sum()) for i in range(6)},'profiles':x.groupby('profile_level').primary_score.agg(['count','mean','std']).to_dict('index'),'modes':x.groupby('mode').primary_score.agg(['count','mean']).to_dict('index'),'grading':x.groupby('grading_status').primary_score.agg(['count','mean']).to_dict('index'),'changing_profiles':int(sum(g.profile_level.nunique()>1 for _,g in groups)),'proctor_works':int(x.proctor_event_count.gt(0).sum()),'replay_works':int(x.idempotency_replay_count.gt(0).sum()),'latency_mean':float(x.processing_latency_ms.mean()),'latency_p95_nearest_rank':int(np.sort(x.processing_latency_ms)[int(np.ceil(.95*len(x)))-1]),'scaled_mean':float(y.mean()*20),'comparisons':tests,'versions':x.test_version_id.unique().tolist()}
    args.output.mkdir(parents=True,exist_ok=True)
    (args.output/'analysis_results.json').write_text(json.dumps(r,ensure_ascii=False,indent=2),encoding='utf-8')
    plt.bar(range(6),list(r['frequency'].values())); plt.xlabel('Первичный балл'); plt.ylabel('Число работ'); plt.xticks(range(6)); plt.tight_layout(); (args.output/'figures').mkdir(exist_ok=True); plt.savefig(args.output/'figures'/'score_distribution.png',dpi=180); plt.close()
    # Additional figures used in the unified report.
    def chart(name, labels, values, ylabel):
        fig, ax = plt.subplots(figsize=(7, 2.7))
        bars = ax.bar(labels, values, color='#167ba5')
        ax.bar_label(bars, fmt='%.2f' if any(isinstance(v, float) for v in values) else '%d', padding=3)
        ax.set_ylabel(ylabel)
        ax.set_ylim(0, max(values)*1.23)
        ax.spines[['top', 'right']].set_visible(False)
        ax.grid(axis='y', alpha=.15)
        fig.tight_layout()
        fig.savefig(args.output/'figures'/name, dpi=180)
        plt.close(fig)
    chart('profiles.png', ['Начальный', 'Средний', 'Продвинутый'], [r['profiles'][k]['mean'] for k in ('beginner','intermediate','advanced')], 'Средний первичный балл')
    chart('grading.png', ['Проверены', 'Ожидают эксперта'], [r['checked'], r['pending']], 'Работы')
    # QA figures are transcribed from Настя.md, not inferred from the CSV.
    chart('submit.png', ['429', '409', 'Не установлен'], [6902, 461, 1], 'Запросы submit')
    print(json.dumps(r,ensure_ascii=False,indent=2))

if __name__=='__main__':
    main()
